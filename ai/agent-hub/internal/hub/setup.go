package hub

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

// SetupResult is what the setup command prints.
type SetupResult struct {
	Library  Library  `json:"library"`
	Count    int      `json:"count"`
	Recovery string   `json:"recovery,omitempty"`
	Checks   []Check  `json:"checks"`
	Warnings []string `json:"warnings"`
}

// Setup applies the global settings, syncs the library and moves disabled skills out of it.
func Setup(c *Config, strictPlugins bool) (SetupResult, error) {
	saved, err := c.readState()
	if err != nil {
		return SetupResult{}, err
	}
	if saved.Has("prunePending") {
		return SetupResult{}, errors.New("Interrupted skill cleanup needs recovery. Run " + restoreHint + " first.")
	}
	library, err := c.library()
	if err != nil {
		return SetupResult{}, err
	}
	if strictPlugins {
		saved.Set("strictPluginConsent", true)
		if err := c.saveState(saved); err != nil {
			return SetupResult{}, err
		}
	}
	if err := c.ConfigureGlobals(); err != nil {
		return SetupResult{}, err
	}
	plan, err := c.SyncPreview()
	if err != nil {
		return SetupResult{}, err
	}
	if _, err := c.SyncApply(plan.Revision); err != nil {
		return SetupResult{}, err
	}
	recovery, err := c.pruneDisabled(library)
	if err != nil {
		return SetupResult{}, err
	}
	state, err := c.Inventory()
	if err != nil {
		return SetupResult{}, err
	}
	return SetupResult{state.Library, len(state.Library.enabled()), recovery, state.Sync.Checks, plan.Warnings}, nil
}

// pruneDisabled moves disabled skill folders to a private backup and returns its path.
func (c *Config) pruneDisabled(library Library) (string, error) {
	disabled := slices.DeleteFunc(slices.Clone(library.Skills), func(s Skill) bool { return s.Enabled })
	if len(disabled) == 0 {
		return "", nil
	}
	recovery := filepath.Join(c.Data, "disabled-skills", time.Now().UTC().Format("2006-01-02T15-04-05-000Z"))
	if err := os.MkdirAll(recovery, 0o700); err != nil {
		return "", err
	}
	pending := make([]any, len(disabled))
	for i, skill := range disabled {
		pending[i] = jsondoc.NewObject("source", skill.folder(), "backup", filepath.Join(recovery, skill.Name))
	}
	if err := c.updateState(func(state *jsondoc.Object) { state.Set("prunePending", pending) }); err != nil {
		return "", err
	}
	for i, skill := range disabled {
		err := os.Rename(skill.folder(), filepath.Join(recovery, skill.Name))
		if err == nil {
			continue
		}
		for _, moved := range slices.Backward(disabled[:i]) {
			err = errors.Join(err, os.Rename(filepath.Join(recovery, moved.Name), moved.folder()))
		}
		return "", errors.Join(err, c.updateState(func(state *jsondoc.Object) { state.Delete("prunePending") }))
	}
	return recovery, c.updateState(func(state *jsondoc.Object) {
		state.Delete("prunePending")
		state.Set("disabledSkillRecovery", recovery)
	})
}

func (c *Config) updateState(change func(*jsondoc.Object)) error {
	state, err := c.readState()
	if err != nil {
		return err
	}
	change(state)
	return c.saveState(state)
}
