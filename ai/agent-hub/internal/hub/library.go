package hub

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

const libraryName = "LX14-AI-Skills"

var skillName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Skill is one folder of the shared library.
type Skill struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Path          string `json:"path"`
	Source        string `json:"source"`
	Enabled       bool   `json:"enabled"`
	Editable      bool   `json:"editable"`
	Compatibility string `json:"compatibility"`
	DocumentID    string `json:"documentId"`
}

func (s Skill) folder() string { return filepath.Dir(s.Path) }

// Library is the shared skill folder and its manifest.
type Library struct {
	Name   string  `json:"name"`
	Path   string  `json:"path"`
	Skills []Skill `json:"-"`
}

func (l Library) enabled() []Skill {
	var skills []Skill
	for _, skill := range l.Skills {
		if skill.Enabled {
			skills = append(skills, skill)
		}
	}
	return skills
}

// fingerprint changes when the enabled set or a skill path changes.
func fingerprint(skills []Skill) string {
	entries := make([]any, len(skills))
	for i, skill := range skills {
		entries[i] = jsondoc.NewObject("name", skill.Name, "path", skill.Path)
	}
	return hash(jsondoc.Stringify(entries))
}

func (c *Config) library() (Library, error) {
	directory := c.ai("skills")
	enabled, err := readManifest(filepath.Join(directory, "manifest.json"))
	if err != nil {
		return Library{}, err
	}
	folders, err := os.ReadDir(directory)
	if err != nil {
		return Library{}, err
	}
	library := Library{Name: libraryName, Path: directory, Skills: []Skill{}}
	for _, folder := range folders {
		file := filepath.Join(directory, folder.Name(), "SKILL.md")
		if !exists(file) {
			continue
		}
		meta, err := readLibrarySkill(directory, file)
		if err != nil {
			return Library{}, err
		}
		if !skillName.MatchString(meta.name) || meta.name != folder.Name() {
			return Library{}, fmt.Errorf("Skill folder and name must match: %s", folder.Name())
		}
		id := hash(file)[:16]
		library.Skills = append(library.Skills, Skill{
			ID:            id,
			Name:          meta.name,
			Description:   meta.description,
			Path:          file,
			Source:        libraryName,
			Enabled:       enabled == nil || slices.Contains(enabled, any(meta.name)),
			Editable:      true,
			Compatibility: "Portable instructions",
			DocumentID:    "skill:" + id,
		})
	}
	for _, name := range enabled {
		if !slices.ContainsFunc(library.Skills, func(s Skill) bool { return s.Name == name }) {
			return Library{}, errors.New("An enabled skill is missing from LX14-AI-Skills.")
		}
	}
	return library, nil
}

// readManifest returns the enabled names, or nil when every skill is enabled.
func readManifest(path string) ([]any, error) {
	text, err := readOr(path, `{"name":"`+libraryName+`"}`)
	if err != nil {
		return nil, err
	}
	manifest, err := jsondoc.ParseObject(text)
	if err != nil {
		return nil, err
	}
	enabled := manifest.Array("enabled")
	if manifest.String("name") != libraryName || manifest.Has("enabled") && enabled == nil || !every(enabled, isString) {
		return nil, errors.New("Invalid LX14-AI-Skills manifest.")
	}
	return enabled, nil
}

func readLibrarySkill(directory, file string) (skillMeta, error) {
	target, err := filepath.EvalSymlinks(file)
	if err != nil {
		return skillMeta{}, err
	}
	if !inside(directory, target) {
		return skillMeta{}, errors.New("Shared skills must resolve inside ai/skills.")
	}
	content, err := os.ReadFile(target)
	if err != nil {
		return skillMeta{}, err
	}
	return parseSkill(string(content))
}

func (c *Config) writeLibrary(skills []Skill) error {
	file := c.ai("skills/manifest.json")
	if _, err := c.backup(file, "library:manifest"); err != nil {
		return err
	}
	names := []any{}
	for _, skill := range skills {
		if skill.Enabled {
			names = append(names, skill.Name)
		}
	}
	manifest := jsondoc.NewObject("name", libraryName, "enabled", names)
	if err := c.write(file, jsondoc.Pretty(manifest)+"\n"); err != nil {
		return err
	}
	c.forgetNative()
	return nil
}

func (c *Config) CreateSkill(name, description, content string) error {
	if !skillName.MatchString(name) || len(name) > 80 {
		return errors.New("Use a skill name with lowercase letters, numbers, and hyphens.")
	}
	description = strings.TrimSpace(description)
	if description == "" || len([]rune(description)) > 2000 {
		return errors.New("Add a description shorter than 2,000 characters.")
	}
	folder := c.ai("skills/" + name)
	if exists(folder) {
		return errors.New("A skill with this name already exists.")
	}
	library, err := c.library()
	if err != nil {
		return err
	}
	if err := os.Mkdir(folder, 0o755); err != nil {
		return err
	}
	text := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", jsondoc.Stringify(name), jsondoc.Stringify(description), content)
	if err := c.write(filepath.Join(folder, "SKILL.md"), text); err != nil {
		return err
	}
	return c.writeLibrary(append(library.Skills, Skill{Name: name, Enabled: true}))
}

func (c *Config) ToggleSkill(id string, enabled bool) error {
	library, err := c.library()
	if err != nil {
		return err
	}
	at := slices.IndexFunc(library.Skills, func(s Skill) bool { return s.ID == id })
	if at < 0 {
		return errors.New("Unknown skill.")
	}
	library.Skills[at].Enabled = enabled
	return c.writeLibrary(library.Skills)
}
