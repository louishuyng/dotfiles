package hub

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"dotfiles/agent-hub/internal/jsondoc"
)

// restorer undoes skill sharing step by step. It saves after each step, so a crash or a
// refused step can be continued by running it again.
type restorer struct {
	home, root, data string
	state            *jsondoc.Object
}

// RestoreSkills recovers an interrupted sync and gives every agent its own skill folder back.
func RestoreSkills(home, root, data string) error {
	r := &restorer{home: home, root: root, data: data}
	content, err := os.ReadFile(r.stateFile())
	if err != nil {
		return err
	}
	if r.state, err = jsondoc.ParseObject(string(content)); err != nil {
		return err
	}
	for _, step := range []struct {
		pending string
		undo    func(any) error
	}{
		{"syncPending", r.undoMove},
		{"nativePending", r.undoNative},
		{"prunePending", r.undoPrune},
	} {
		if err := r.drain(step.pending, step.undo); err != nil {
			return err
		}
	}
	if err := r.restoreRoots(); err != nil {
		return err
	}
	r.state.Delete("sync")
	return r.save()
}

func (r *restorer) stateFile() string { return filepath.Join(r.data, "state.json") }

func (r *restorer) save() error { return writeAtomic(r.stateFile(), jsondoc.Pretty(r.state)) }

func (r *restorer) drain(key string, undo func(any) error) error {
	for {
		pending := r.state.Array(key)
		if len(pending) == 0 {
			r.state.Delete(key)
			return nil
		}
		last := len(pending) - 1
		if err := undo(pending[last]); err != nil {
			return err
		}
		r.state.Set(key, pending[:last])
		if err := r.save(); err != nil {
			return err
		}
	}
}

func (r *restorer) undoMove(item any) error {
	entry, _ := item.(*jsondoc.Object)
	path := entry.String("path")
	source := entry.String("source")
	previous := entry.String("previous")
	if entry.IsTrue("replaceRoot") {
		managed := linksTo(path, source)
		if previous != "" && exists(previous) {
			if err := replaceRoot(path, previous, managed); err != nil {
				return err
			}
		} else if previous == "" && managed {
			if err := removeFile(path); err != nil {
				return err
			}
		}
	}
	if displaced := entry.String("exportPrevious"); displaced != "" && exists(displaced) {
		if exists(source) && hasRealFiles(source) {
			return fmt.Errorf("Refusing to delete changed export: %s", source)
		}
		if err := os.RemoveAll(source); err != nil {
			return err
		}
		if err := os.Rename(displaced, source); err != nil {
			return err
		}
	}
	return os.RemoveAll(entry.String("stage"))
}

// replaceRoot puts an agent's own folder back in place of the managed link.
func replaceRoot(path, previous string, managed bool) error {
	present, _, err := isRealFolder(path)
	if err != nil {
		return err
	}
	if present && !managed {
		return fmt.Errorf("Refusing to replace changed skill root: %s", path)
	}
	if err := removeFile(path); err != nil {
		return err
	}
	return os.Rename(previous, path)
}

func (r *restorer) undoNative(item any) error {
	id, _ := item.(string)
	if !backupID.MatchString(id) {
		return errors.New("Invalid native recovery backup.")
	}
	content, err := os.ReadFile(filepath.Join(r.data, "backups", id+".json"))
	if err != nil {
		return err
	}
	backup, err := jsondoc.ParseObject(string(content))
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(r.root)
	if err != nil {
		return err
	}
	allowed := []string{root}
	for _, relative := range []string{".codex", ".claude", ".config/opencode", ".pi/agent"} {
		allowed = append(allowed, filepath.Join(r.home, relative))
	}
	path := backup.String("path")
	if !insideAny(allowed, filepath.Clean(path)) {
		return errors.New("Native recovery target is outside managed roots.")
	}
	if !backup.IsTrue("existed") {
		return removeFile(path)
	}
	return writeAtomic(path, backup.String("content"))
}

func (r *restorer) undoPrune(item any) error {
	move, _ := item.(*jsondoc.Object)
	source := filepath.Clean(move.String("source"))
	backup := filepath.Clean(move.String("backup"))
	skills, err := filepath.EvalSymlinks(filepath.Join(r.root, "ai/skills"))
	if err != nil {
		return err
	}
	if !inside(skills, source) || !inside(filepath.Join(r.data, "disabled-skills"), backup) {
		return errors.New("Invalid skill prune recovery paths.")
	}
	if !exists(backup) {
		return nil
	}
	if exists(source) {
		return fmt.Errorf("Refusing to replace changed skill source: %s", source)
	}
	return os.Rename(backup, source)
}

func (r *restorer) isManaged(path string) bool {
	link, err := os.Readlink(path)
	return err == nil && inside(filepath.Join(r.data, "skills"), link)
}

func (r *restorer) restoreRoots() error {
	rollback := r.state.Object("sync").Array("rollback")
	resuming := r.state.Object("restorePending").String("path")
	// Check every root first, so a refusal leaves all of them shared.
	for _, item := range rollback {
		entry, _ := item.(*jsondoc.Object)
		path := entry.String("path")
		previous := entry.String("previous")
		if path == resuming {
			continue
		}
		if !r.isManaged(path) {
			return fmt.Errorf("Refusing to replace changed skill root: %s", path)
		}
		if previous != "" && !exists(previous) {
			return fmt.Errorf("Original skill root is missing: %s", previous)
		}
	}
	for len(rollback) > 0 {
		last := len(rollback) - 1
		entry, _ := rollback[last].(*jsondoc.Object)
		r.state.Set("restorePending", entry)
		if err := r.save(); err != nil {
			return err
		}
		if err := r.restoreRoot(entry); err != nil {
			return err
		}
		rollback = rollback[:last]
		r.state.Object("sync").Set("rollback", rollback)
		r.state.Delete("restorePending")
		if err := r.save(); err != nil {
			return err
		}
	}
	return nil
}

func (r *restorer) restoreRoot(entry *jsondoc.Object) error {
	path := entry.String("path")
	previous := entry.String("previous")
	managed := r.isManaged(path)
	if previous != "" && exists(previous) {
		return replaceRoot(path, previous, managed)
	}
	if managed {
		return removeFile(path)
	}
	return nil
}
