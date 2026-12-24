package hub

import (
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

type nativeSpec struct {
	ID          string `json:"id"`
	Marketplace string `json:"marketplace,omitempty"`
	Source      string `json:"source,omitempty"`
}

type NativeStatus struct {
	ID        string `json:"id"`
	Installed bool   `json:"installed"`
	Version   string `json:"version,omitempty"`
	Commit    string `json:"commit,omitempty"`
	Error     string `json:"error,omitempty"`
}

type NativeResult struct {
	Target string `json:"target"`
	OK     bool   `json:"ok"`
	Action string `json:"action,omitempty"`
	Error  string `json:"error,omitempty"`
}

func (v *Vendors) nativeStatus(manifest vendorManifest) map[string]NativeStatus {
	statuses := map[string]NativeStatus{}
	for target, spec := range manifest.Native {
		var status NativeStatus
		var err error
		switch target {
		case "claude":
			status, err = v.claudeStatus(spec.ID)
		case "grok-build":
			status, err = v.grokStatus(spec.ID)
		default:
			status.Error = "Unsupported agent."
		}
		if err != nil {
			status.Error = "Status could not be read."
			if isMissing(err) || errors.Is(err, exec.ErrNotFound) {
				status.Error = "Not installed on this Mac."
			}
		}
		status.ID = spec.ID
		statuses[target] = status
	}
	return statuses
}

func (v *Vendors) claudeStatus(id string) (NativeStatus, error) {
	content, err := os.ReadFile(filepath.Join(v.home, ".claude/plugins/installed_plugins.json"))
	if err != nil {
		return NativeStatus{}, err
	}
	registry, err := jsondoc.ParseObject(string(content))
	if err != nil {
		return NativeStatus{}, err
	}
	entry, _ := installedPlugin(registry.Object("plugins").Get(id))
	return NativeStatus{Installed: entry != nil, Version: entry.String("version"), Commit: entry.String("gitCommitSha")}, nil
}

func (v *Vendors) grokStatus(id string) (NativeStatus, error) {
	output, err := v.run(shortWait, "grok", "plugin", "list", "--json")
	if err != nil {
		return NativeStatus{}, err
	}
	var plugins []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(output), &plugins); err != nil {
		return NativeStatus{}, err
	}
	for _, plugin := range plugins {
		if plugin.Name == id {
			return NativeStatus{Installed: true, Version: plugin.Version}, nil
		}
	}
	return NativeStatus{}, nil
}

// SyncNative installs or updates the agents' own copies of a vendored plugin.
func (v *Vendors) SyncNative(name string) ([]NativeResult, error) {
	manifest, err := v.manifest(name)
	if err != nil {
		return nil, err
	}
	statuses := v.nativeStatus(manifest)
	results := []NativeResult{}
	for _, target := range manifest.raw.Object("native").Keys() {
		installed := statuses[target].Installed
		result := NativeResult{Target: target, OK: true, Action: "installed"}
		if installed {
			result.Action = "updated"
		}
		if err := v.updateNative(target, manifest.Native[target], installed); err != nil {
			result = NativeResult{Target: target, Error: commandError(err)}
		}
		results = append(results, result)
	}
	return results, nil
}

func (v *Vendors) updateNative(target string, spec nativeSpec, installed bool) error {
	var err error
	switch {
	case target == "claude" && installed:
		_, err = v.run(longWait, "claude", "plugin", "update", spec.ID)
	case target == "claude":
		// Adding a marketplace that is already known fails, which is fine.
		v.run(longWait, "claude", "plugin", "marketplace", "add", spec.Marketplace)
		_, err = v.run(longWait, "claude", "plugin", "install", spec.ID)
	case target == "grok-build" && installed:
		_, err = v.run(longWait, "grok", "plugin", "update", spec.ID)
	case target == "grok-build":
		// Git installs need --trust; the source comes from the repository's own vendor.json.
		_, err = v.run(longWait, "grok", "plugin", "install", spec.Source, "--trust")
	default:
		err = errors.New("Unsupported agent.")
	}
	return err
}

// commandError keeps the last line a command wrote, which holds its reason.
func commandError(err error) string {
	if isMissing(err) || errors.Is(err, exec.ErrNotFound) {
		return "CLI not installed."
	}
	text := err.Error()
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		text = string(exit.Stderr)
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return lines[len(lines)-1]
}
