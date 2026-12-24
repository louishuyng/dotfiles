package hub

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

const (
	refreshAction = "Refresh shared catalogue"
	restoreHint   = "agent-hub service restore-skills"
)

type syncTarget struct {
	Target string `json:"target"`
	Path   string `json:"path"`
	Source string `json:"source"`
}

type SyncChange struct {
	Target string `json:"target"`
	Action string `json:"action"`
	Path   string `json:"path"`
	Source string `json:"source"`
}

type SyncPlan struct {
	Revision string       `json:"revision"`
	Changes  []SyncChange `json:"changes"`
	Warnings []string     `json:"warnings"`
	Count    int          `json:"count"`
}

type syncPlan struct {
	SyncPlan
	entries []Skill
	audit   *skillAudit
}

// syncTargets lists the skill folder of each agent on this Mac.
func (c *Config) syncTargets() []syncTarget {
	folders := [][2]string{{"codex", ".agents/skills"}, {"claude", ".claude/skills"}, {"opencode", ".config/opencode/skills"}}
	for _, optional := range [][2]string{
		{"pi", ".pi/agent/skills/" + libraryName},
		{"gemini", ".gemini/skills"},
		{"copilot", ".copilot/skills"},
		{"cursor", ".cursor/skills"},
		{"grok-build", ".grok/skills"},
	} {
		at := slices.IndexFunc(definitions, func(d definition) bool { return d.id == optional[0] })
		if definitions[at].available(c.Home) {
			folders = append(folders, optional)
		}
	}
	// omp has no catalogue entry, so its config directory alone marks it installed.
	if exists(c.home(".omp/agent")) {
		folders = append(folders, [2]string{"omp", ".omp/agent/skills"})
	}
	targets := make([]syncTarget, len(folders))
	for i, folder := range folders {
		targets[i] = syncTarget{folder[0], c.home(folder[1]), filepath.Join(c.Data, "skills", folder[0])}
	}
	return targets
}

func (c *Config) SyncPreview() (SyncPlan, error) {
	library, err := c.library()
	if err != nil {
		return SyncPlan{}, err
	}
	audit, err := c.auditSkills(library, true)
	if err != nil {
		return SyncPlan{}, err
	}
	if slices.ContainsFunc(audit.issues["codex"], isCodexFailure) {
		return SyncPlan{}, fmt.Errorf("Cannot safely reconcile Codex: %s", strings.Join(audit.issues["codex"], "; "))
	}
	entries := library.enabled()
	plan := SyncPlan{Changes: []SyncChange{}, Warnings: []string{}, Count: len(entries)}
	if len(audit.plugins) > 0 {
		plan.Warnings = append(plan.Warnings, fmt.Sprintf("%d Claude plugins contribute extra skills. Exact counts require disabling these plugins and their hooks: %s", len(audit.plugins), strings.Join(audit.plugins, ", ")))
	}
	for _, target := range c.targets() {
		action := "Link shared catalogue"
		if linksTo(target.Path, target.Source) {
			action = refreshAction
		} else if exists(target.Path) {
			action = "Back up existing skills and link shared catalogue"
		}
		plan.Changes = append(plan.Changes, SyncChange{target.Target, action, target.Path, target.Source})
	}
	openCode, err := readObject(c.home(".config/opencode/opencode.jsonc"))
	if err != nil {
		return SyncPlan{}, err
	}
	if len(openCode.Array("skills")) > 0 {
		plan.Warnings = append(plan.Warnings, "OpenCode has additional explicit skill sources. These can override shared files; remove them for strict shared-library precedence.")
	}
	plan.Warnings = append(plan.Warnings, "Sync enforces the enabled LX14-AI-Skills set, including Codex. Native skill sources must be disabled for exact global parity. Restart agents after sync; project-scoped skills require a separate project audit.")
	if plan.Revision, err = c.planRevision(entries, audit, plan.Changes); err != nil {
		return SyncPlan{}, err
	}
	c.plan = &syncPlan{plan, entries, audit}
	return plan, nil
}

func isCodexFailure(issue string) bool {
	for _, expected := range []string{"extra native skill", "duplicate native skill", "not enabled in Codex"} {
		if strings.Contains(issue, expected) {
			return false
		}
	}
	return true
}

// planRevision covers everything a sync replaces, so a stale preview cannot be applied.
func (c *Config) planRevision(entries []Skill, audit *skillAudit, changes []SyncChange) (string, error) {
	var snapshot strings.Builder
	for _, file := range nativeFiles {
		content, err := readOr(c.home(file.path), "")
		if err != nil {
			return "", err
		}
		fmt.Fprintln(&snapshot, hash(content))
	}
	for _, skill := range audit.native.Skills {
		fmt.Fprintf(&snapshot, "%q %t\n", skill.Path, skill.Enabled)
	}
	fmt.Fprintf(&snapshot, "%s\n%q", fingerprint(entries), changes)
	return hash(snapshot.String()), nil
}

var nativeFiles = []struct{ id, path string }{
	{"native:codex", ".codex/config.toml"},
	{"native:claude", ".claude/settings.json"},
	{"native:opencode-skills", ".config/opencode/opencode.jsonc"},
	{"native:pi", ".pi/agent/settings.json"},
}

type exportedSkill struct{ name, source string }

func exportSkills(entries []Skill) ([]exportedSkill, error) {
	seen := map[string]bool{}
	var exported []exportedSkill
	for _, skill := range entries {
		name := exportName(skill.Name)
		if seen[name] {
			return nil, fmt.Errorf("Duplicate exported skill name: %s", name)
		}
		seen[name] = true
		folder, err := filepath.EvalSymlinks(skill.folder())
		if err != nil {
			return nil, err
		}
		exported = append(exported, exportedSkill{name, folder})
	}
	return exported, nil
}

func (c *Config) SyncApply(revision string) (int, error) {
	if c.plan == nil || c.plan.Revision != revision {
		return 0, errors.New("Preview skill sharing before applying it.")
	}
	fresh, err := c.SyncPreview()
	if err != nil {
		return 0, err
	}
	if fresh.Revision != revision {
		return 0, errors.New("The catalogue changed. Review a fresh preview.")
	}
	plan := c.plan
	saved, err := c.readState()
	if err != nil {
		return 0, err
	}
	if saved.Has("syncPending") || saved.Has("nativePending") {
		return 0, errors.New("An interrupted sync needs recovery. Run " + restoreHint + " first.")
	}
	exported, err := exportSkills(plan.entries)
	if err != nil {
		return 0, err
	}
	moves, err := planMoves(plan.Changes)
	if err != nil {
		return 0, err
	}
	if _, err := c.Inventory(); err != nil {
		return 0, err
	}
	swap := &swap{config: c, moves: moves}
	if err := swap.run(plan, exported); err != nil {
		return 0, err
	}
	return len(plan.entries), nil
}

// MaintainSync repeats an accepted sync when the library or the set of agents changed.
func (c *Config) MaintainSync(activate bool) error {
	saved, err := c.readState()
	if err != nil {
		return err
	}
	sync := saved.Object("sync")
	if sync == nil && !activate {
		return nil
	}
	library, err := c.library()
	if err != nil {
		return err
	}
	synced := sync.Array("targets")
	isNew := func(target syncTarget) bool { return !slices.Contains(synced, any(target.Target)) }
	if fingerprint(library.enabled()) == sync.String("fingerprint") && !slices.ContainsFunc(c.targets(), isNew) {
		return nil
	}
	plan, err := c.SyncPreview()
	if err != nil {
		return err
	}
	for _, change := range plan.Changes {
		if change.Action != refreshAction && slices.Contains(synced, any(change.Target)) {
			return errors.New("A shared skill root changed outside Agent Hub. Review sync before replacing it.")
		}
	}
	_, err = c.SyncApply(plan.Revision)
	return err
}

func syncRecord(plan *syncPlan, saved *jsondoc.Object, moves []*move) *jsondoc.Object {
	targets := []any{}
	for _, change := range plan.Changes {
		targets = append(targets, change.Target)
	}
	rollback := slices.Clone(saved.Object("sync").Array("rollback"))
	for _, move := range moves {
		if move.replaceRoot {
			rollback = append(rollback, jsondoc.NewObject("path", move.Path, "previous", orNull(move.previous)))
		}
	}
	if rollback == nil {
		rollback = []any{}
	}
	return jsondoc.NewObject(
		"count", len(plan.entries),
		"targets", targets,
		"fingerprint", fingerprint(plan.entries),
		"updatedAt", isoTime(time.Now()),
		"rollback", rollback,
	)
}

func orNull(text string) any {
	if text == "" {
		return nil
	}
	return text
}

func isRealFolder(path string) (present, folder bool, err error) {
	info, err := os.Lstat(path)
	if isMissing(err) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, info.IsDir(), nil
}
