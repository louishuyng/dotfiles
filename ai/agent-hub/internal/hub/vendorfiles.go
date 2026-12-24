package hub

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

type vendorFile struct {
	content string
	mode    fs.FileMode
}

// files reads the vendored part of a folder, keyed by slash-separated path.
func (m vendorManifest) files(root string) (map[string]vendorFile, error) {
	found := map[string]vendorFile{}
	for _, item := range m.Include {
		if err := m.collect(root, path.Clean(item), found); err != nil && !isMissing(err) {
			return nil, err
		}
	}
	return found, nil
}

func (m vendorManifest) collect(root, relative string, found map[string]vendorFile) error {
	if slices.ContainsFunc(m.Exclude, func(item string) bool { return relative == item || strings.HasPrefix(relative, item+"/") }) {
		return nil
	}
	full := filepath.Join(root, relative)
	info, err := os.Lstat(full)
	if err != nil {
		return err
	}
	// A link could point outside the repository, and agents follow vendored paths.
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Upstream contains a symlink at %s; refusing to vendor it.", relative)
	}
	if !info.IsDir() {
		content, err := os.ReadFile(full)
		found[relative] = vendorFile{string(content), info.Mode().Perm()}
		return err
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := m.collect(root, path.Join(relative, entry.Name()), found); err != nil {
			return err
		}
	}
	return nil
}

func diffFiles(current, next map[string]vendorFile) []VendorChange {
	changes := []VendorChange{}
	for file, upstream := range next {
		if existing, ok := current[file]; !ok {
			changes = append(changes, VendorChange{file, "added"})
		} else if existing.content != upstream.content {
			changes = append(changes, VendorChange{file, "changed"})
		}
	}
	for file := range current {
		if _, ok := next[file]; !ok {
			changes = append(changes, VendorChange{file, "removed"})
		}
	}
	slices.SortFunc(changes, func(a, b VendorChange) int { return strings.Compare(a.Path, b.Path) })
	return changes
}

func (s *vendorStage) write(folder string, manifest vendorManifest) error {
	files, err := manifest.files(s.repo)
	if err != nil {
		return err
	}
	for name, file := range files {
		target := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(file.content), file.mode); err != nil {
			return err
		}
	}
	manifest.raw.Set("commit", s.Commit)
	manifest.raw.Set("version", s.Version)
	manifest.raw.Set("date", s.Date)
	return os.WriteFile(filepath.Join(folder, "vendor.json"), []byte(jsondoc.Pretty(manifest.raw)+"\n"), 0o644)
}
