package hub

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"dotfiles/agent-hub/internal/jsondoc"
)

// move replaces one managed export, and the agent's skill folder when it is not a link yet.
type move struct {
	SyncChange
	stage string
	// exportPrevious and previous are where displaced folders wait; empty when nothing was there.
	exportPrevious string
	previous       string
	preserveExport bool
	replaceRoot    bool
}

// record is the crash journal that restore-skills reads.
func (m *move) record() *jsondoc.Object {
	return jsondoc.NewObject(
		"target", m.Target,
		"action", m.Action,
		"path", m.Path,
		"source", m.Source,
		"preserveExport", m.preserveExport,
		"stage", m.stage,
		"exportPrevious", orNull(m.exportPrevious),
		"previous", orNull(m.previous),
		"replaceRoot", m.replaceRoot,
	)
}

// planMoves checks every destination before any live folder changes.
func planMoves(changes []SyncChange) ([]*move, error) {
	suffix := newID()
	var moves []*move
	for _, change := range changes {
		m := &move{SyncChange: change, stage: change.Source + ".stage-" + suffix}
		present, folder, err := isRealFolder(change.Source)
		if err != nil {
			return nil, err
		}
		if present {
			if !folder {
				return nil, errors.New("Managed export must be a directory.")
			}
			m.exportPrevious = change.Source + ".before-" + suffix
			m.preserveExport = hasRealFiles(change.Source)
		}
		present, _, err = isRealFolder(change.Path)
		if err != nil {
			return nil, err
		}
		m.replaceRoot = !linksTo(change.Path, change.Source)
		if present && m.replaceRoot {
			m.previous = change.Path + ".before-agent-hub-" + suffix
		}
		moves = append(moves, m)
	}
	return moves, nil
}

// hasRealFiles is true when someone added files to an export that should hold only links.
func hasRealFiles(directory string) bool {
	entries, err := os.ReadDir(directory)
	return err != nil || slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Type()&os.ModeSymlink == 0 })
}

type snapshot struct {
	path    string
	content *string
}

// swap is one all-or-nothing sync.
type swap struct {
	config *Config
	moves  []*move
	undo   []func() error
	native []snapshot
}

func (s *swap) run(plan *syncPlan, exported []exportedSkill) error {
	c := s.config
	defer s.removeStages()
	backups, err := s.backupNative()
	if err != nil {
		return err
	}
	preserved, err := c.readState()
	if err != nil {
		return err
	}
	if err := s.commit(plan, exported, preserved, backups); err != nil {
		if s.rollback(preserved) != nil {
			return errors.New("Sync recovery could not finish. Backups are preserved; run " + restoreHint + ".")
		}
		return err
	}
	for _, m := range s.moves {
		if m.exportPrevious != "" && !m.preserveExport {
			if err := os.RemoveAll(m.exportPrevious); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *swap) backupNative() ([]any, error) {
	c := s.config
	var backups []any
	for _, file := range nativeFiles {
		doc, target, err := c.resolveDocument(file.id)
		if err != nil {
			return nil, err
		}
		for _, copy := range []struct{ path, id string }{{target, file.id}, {doc.source, "source:" + file.id}} {
			content, err := readOptional(copy.path)
			if err != nil {
				return nil, err
			}
			id, err := c.backup(copy.path, copy.id)
			if err != nil {
				return nil, err
			}
			s.native = append(s.native, snapshot{copy.path, content})
			backups = append(backups, id)
		}
	}
	return backups, nil
}

func (s *swap) commit(plan *syncPlan, exported []exportedSkill, preserved *jsondoc.Object, backups []any) error {
	c := s.config
	journal := []any{}
	for _, m := range s.moves {
		if err := m.prepare(exported); err != nil {
			return err
		}
		journal = append(journal, m.record())
	}
	pending := jsondoc.Clone(preserved).(*jsondoc.Object)
	pending.Set("syncPending", journal)
	pending.Set("nativePending", backups)
	if err := c.saveState(pending); err != nil {
		return err
	}
	library, err := c.library()
	if err != nil {
		return err
	}
	if err := c.enforceNativeSkills(library, plan.audit); err != nil {
		return err
	}
	for _, m := range s.moves {
		if err := s.apply(m); err != nil {
			return err
		}
	}
	next := jsondoc.Clone(preserved).(*jsondoc.Object)
	next.Set("sync", syncRecord(plan, preserved, s.moves))
	return c.saveState(next)
}

func (m *move) prepare(exported []exportedSkill) error {
	if err := os.MkdirAll(m.stage, 0o700); err != nil {
		return err
	}
	for _, skill := range exported {
		if err := os.Symlink(skill.source, filepath.Join(m.stage, skill.name)); err != nil {
			return err
		}
	}
	return os.MkdirAll(filepath.Dir(m.Path), 0o700)
}

func (s *swap) rename(from, to string) error {
	if err := os.Rename(from, to); err != nil {
		return err
	}
	s.undo = append(s.undo, func() error { return os.Rename(to, from) })
	return nil
}

func (s *swap) apply(m *move) error {
	if m.exportPrevious != "" {
		if err := s.rename(m.Source, m.exportPrevious); err != nil {
			return err
		}
	}
	if err := s.rename(m.stage, m.Source); err != nil {
		return err
	}
	if !m.replaceRoot {
		return nil
	}
	if m.previous != "" {
		if err := s.rename(m.Path, m.previous); err != nil {
			return err
		}
	}
	if err := os.Symlink(m.Source, m.Path); err != nil {
		return err
	}
	s.undo = append(s.undo, func() error { return removeFile(m.Path) })
	return nil
}

// rollback puts back every folder and native file. Restoring unchanged files is harmless.
func (s *swap) rollback(preserved *jsondoc.Object) error {
	c := s.config
	var failures []error
	for _, undo := range slices.Backward(s.undo) {
		failures = append(failures, undo())
	}
	for _, file := range s.native {
		if file.content != nil {
			failures = append(failures, c.write(file.path, *file.content))
		} else {
			failures = append(failures, removeFile(file.path))
		}
	}
	c.codex.Close()
	c.forgetNative()
	if err := errors.Join(failures...); err != nil {
		return err
	}
	return c.saveState(preserved)
}

func (s *swap) removeStages() {
	for _, m := range s.moves {
		os.RemoveAll(m.stage)
	}
}
