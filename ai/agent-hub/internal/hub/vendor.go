package hub

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

// vendorRef is a branch, tag or commit. A leading '-' would be read as a git option.
var vendorRef = regexp.MustCompile(`^[A-Za-z0-9._/][A-Za-z0-9._/-]{0,127}$`)

func validRef(ref string) bool { return vendorRef.MatchString(ref) && !strings.Contains(ref, "..") }

// runner starts a command and returns its output. Tests replace it.
type runner func(timeout time.Duration, command string, args ...string) (string, error)

func runCommand(timeout time.Duration, command string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, cmp.Or(executable(command), command), args...).Output()
	return string(output), err
}

const (
	shortWait = 30 * time.Second
	longWait  = 3 * time.Minute
)

// Vendors updates the plugins copied into ai/vendor.
type Vendors struct {
	home   string
	folder string
	cache  string
	run    runner
	now    func() time.Time
	stages map[string]*vendorStage
}

type vendorStage struct {
	VendorPlan
	folder, repo string
}

type vendorManifest struct {
	Name    string                `json:"name"`
	Title   string                `json:"title,omitempty"`
	Repo    string                `json:"repo"`
	Ref     string                `json:"ref"`
	Commit  string                `json:"commit"`
	Version string                `json:"version"`
	Date    string                `json:"date"`
	Skill   string                `json:"skill"`
	Include []string              `json:"include"`
	Exclude []string              `json:"exclude"`
	Native  map[string]nativeSpec `json:"native"`

	// raw keeps the order and any extra fields for writing the file back.
	raw *jsondoc.Object
}

type VendorCheck struct {
	Commit    string `json:"commit,omitempty"`
	Ref       string `json:"ref,omitempty"`
	CheckedAt string `json:"checkedAt,omitempty"`
	Error     string `json:"error,omitempty"`
}

type Vendor struct {
	Name    string                  `json:"name"`
	Title   string                  `json:"title,omitempty"`
	Repo    string                  `json:"repo"`
	Ref     string                  `json:"ref"`
	Commit  string                  `json:"commit"`
	Version string                  `json:"version"`
	Date    string                  `json:"date"`
	Skill   string                  `json:"skill"`
	Path    string                  `json:"path"`
	Latest  *VendorCheck            `json:"latest,omitempty"`
	Native  map[string]NativeStatus `json:"native"`
}

type VendorChange struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

type VendorVersion struct {
	Commit  string `json:"commit"`
	Version string `json:"version"`
}

type VendorPlan struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Ref     string         `json:"ref"`
	Commit  string         `json:"commit"`
	Date    string         `json:"date"`
	Version string         `json:"version"`
	From    VendorVersion  `json:"from"`
	Changes []VendorChange `json:"changes"`
}

func NewVendors(home, root, data string) *Vendors {
	return &Vendors{
		home:   home,
		folder: filepath.Join(root, "ai/vendor"),
		cache:  filepath.Join(data, "vendors.json"),
		run:    runCommand,
		now:    time.Now,
		stages: map[string]*vendorStage{},
	}
}

func (v *Vendors) manifest(name string) (vendorManifest, error) {
	var manifest vendorManifest
	if !skillName.MatchString(name) {
		return manifest, errors.New("Choose a vendored plugin.")
	}
	content, err := os.ReadFile(filepath.Join(v.folder, name, "vendor.json"))
	if err != nil {
		return manifest, err
	}
	incomplete := fmt.Errorf("%s/vendor.json is incomplete.", name)
	if json.Unmarshal(content, &manifest) != nil {
		return manifest, incomplete
	}
	if manifest.raw, err = jsondoc.ParseObject(string(content)); err != nil {
		return manifest, incomplete
	}
	if manifest.Name != name || manifest.Repo == "" || !validRef(manifest.Ref) || len(manifest.Include) == 0 {
		return manifest, incomplete
	}
	return manifest, nil
}

func (v *Vendors) names() []string {
	entries, _ := os.ReadDir(v.folder)
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names
}

func (v *Vendors) checks() (map[string]*VendorCheck, error) {
	checks := map[string]*VendorCheck{}
	content, err := readOr(v.cache, "{}")
	if err != nil {
		return nil, err
	}
	return checks, json.Unmarshal([]byte(content), &checks)
}

func (v *Vendors) List() ([]Vendor, error) {
	checks, err := v.checks()
	if err != nil {
		return nil, err
	}
	vendors := []Vendor{}
	for _, name := range v.names() {
		m, err := v.manifest(name)
		if err != nil {
			continue
		}
		vendors = append(vendors, Vendor{m.Name, m.Title, m.Repo, m.Ref, m.Commit, m.Version, m.Date, m.Skill, filepath.Join(v.folder, name), checks[name], v.nativeStatus(m)})
	}
	return vendors, nil
}

// Check records the newest upstream commit of the pinned ref.
func (v *Vendors) Check(name string) (*VendorCheck, error) {
	manifest, err := v.manifest(name)
	if err != nil {
		return nil, err
	}
	checks, err := v.checks()
	if err != nil {
		return nil, err
	}
	check := checks[name]
	if check == nil {
		check = &VendorCheck{}
	}
	output, err := v.run(shortWait, "git", "ls-remote", "--", manifest.Repo, manifest.Ref)
	if err != nil {
		check.Error = "Upstream could not be reached."
	} else {
		commit, _, _ := strings.Cut(output, "\t")
		check = &VendorCheck{Commit: commit, Ref: manifest.Ref}
	}
	check.CheckedAt = isoTime(v.now())
	checks[name] = check
	content, err := json.Marshal(checks)
	if err != nil {
		return nil, err
	}
	return check, writeAtomic(v.cache, string(content))
}

// CheckStale asks upstream at most once a day.
func (v *Vendors) CheckStale() error {
	checks, err := v.checks()
	if err != nil {
		return err
	}
	for _, name := range v.names() {
		if _, err := v.manifest(name); err != nil {
			continue
		}
		if check := checks[name]; check != nil {
			checkedAt, err := time.Parse(time.RFC3339, check.CheckedAt)
			if err == nil && v.now().Sub(checkedAt) <= 24*time.Hour {
				continue
			}
		}
		if _, err := v.Check(name); err != nil {
			return err
		}
	}
	return nil
}

// Preview clones the wanted ref into a temporary folder and lists what an update would change.
func (v *Vendors) Preview(name, ref string) (VendorPlan, error) {
	manifest, err := v.manifest(name)
	if err != nil {
		return VendorPlan{}, err
	}
	ref = cmp.Or(ref, manifest.Ref)
	if !validRef(ref) {
		return VendorPlan{}, errors.New("Use a branch, tag, or commit name.")
	}
	v.Discard(name)
	folder, err := os.MkdirTemp("", "agent-hub-vendor-"+name+"-")
	if err != nil {
		return VendorPlan{}, err
	}
	stage := &vendorStage{folder: folder, repo: filepath.Join(folder, "repo")}
	if stage.VendorPlan, err = v.stage(stage.repo, ref, manifest); err != nil {
		os.RemoveAll(folder)
		return VendorPlan{}, err
	}
	v.stages[name] = stage
	return stage.VendorPlan, nil
}

func (v *Vendors) stage(repo, ref string, manifest vendorManifest) (VendorPlan, error) {
	if _, err := v.run(longWait, "git", "clone", "--quiet", "--no-checkout", "--", manifest.Repo, repo); err != nil {
		return VendorPlan{}, errors.New(commandError(err))
	}
	if _, err := v.run(longWait, "git", "-C", repo, "checkout", "--quiet", "--detach", ref, "--"); err != nil {
		return VendorPlan{}, fmt.Errorf("Upstream has no ref named %s.", ref)
	}
	for _, item := range manifest.Include {
		if _, err := os.Lstat(filepath.Join(repo, item)); err != nil {
			return VendorPlan{}, fmt.Errorf("Upstream no longer has %s. Review the wrapper skill before updating.", item)
		}
	}
	head, err := v.run(shortWait, "git", "-C", repo, "log", "-1", "--format=%H %cs")
	if err != nil {
		return VendorPlan{}, err
	}
	commit, date, _ := strings.Cut(strings.TrimSpace(head), " ")
	next, err := manifest.files(repo)
	if err != nil {
		return VendorPlan{}, err
	}
	current, err := manifest.files(filepath.Join(v.folder, manifest.Name))
	if err != nil {
		return VendorPlan{}, err
	}
	var plugin struct {
		Version string `json:"version"`
	}
	if content, err := os.ReadFile(filepath.Join(repo, "plugin.json")); err == nil {
		if err := json.Unmarshal(content, &plugin); err != nil {
			return VendorPlan{}, err
		}
	}
	return VendorPlan{
		ID:      fmt.Sprintf("%s-%.12s-%d", manifest.Name, commit, v.now().UnixMilli()),
		Name:    manifest.Name,
		Ref:     ref,
		Commit:  commit,
		Date:    date,
		Version: cmp.Or(plugin.Version, manifest.Version),
		From:    VendorVersion{manifest.Commit, manifest.Version},
		Changes: diffFiles(current, next),
	}, nil
}

// Discard deletes an unused preview.
func (v *Vendors) Discard(name string) {
	if stage := v.stages[name]; stage != nil {
		delete(v.stages, name)
		os.RemoveAll(stage.folder)
	}
}

// Apply swaps the vendored folder for the previewed one.
func (v *Vendors) Apply(name, id string) (VendorVersion, error) {
	manifest, err := v.manifest(name)
	if err != nil {
		return VendorVersion{}, err
	}
	stage := v.stages[name]
	if stage == nil || stage.ID != id {
		return VendorVersion{}, errors.New("This preview expired. Check for updates again.")
	}
	defer v.Discard(name)
	target := filepath.Join(v.folder, name)
	suffix := newID()
	next := target + ".next-" + suffix
	previous := target + ".prev-" + suffix
	defer os.RemoveAll(next)
	if err := stage.write(next, manifest); err != nil {
		return VendorVersion{}, err
	}
	if err := os.Rename(target, previous); err != nil {
		return VendorVersion{}, err
	}
	if err := os.Rename(next, target); err != nil {
		return VendorVersion{}, errors.Join(err, os.Rename(previous, target))
	}
	return VendorVersion{stage.Commit, stage.Version}, os.RemoveAll(previous)
}
