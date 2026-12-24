package hub

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
	"sync"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

// Server is the local web application.
type Server struct {
	// config guards Config and Shared, which are not safe for concurrent use.
	config   sync.Mutex
	settings *Config
	shared   *Shared
	usage    *Usage
	service  *Service
	codex    Codex

	// updates serialises vendor changes, which can wait minutes for the network.
	updates sync.Mutex
	vendors *Vendors

	token   string
	dist    string
	actions map[string]action
	stop    chan struct{}

	mu sync.Mutex
	// startup and maintenance hold the last failure of each, shown as a warning.
	startup, maintenance string
}

// NewServer applies the repository configuration once. A failure there becomes a warning,
// so the page still opens for repairs.
func NewServer(home, root, data string, codex Codex) (*Server, error) {
	settings, err := NewConfig(home, root, data, codex)
	if err != nil {
		return nil, err
	}
	secret := make([]byte, 32)
	rand.Read(secret)
	s := &Server{
		settings: settings,
		shared:   NewShared(settings),
		usage:    NewUsage(settings.Home, filepath.Join(settings.Data, "cache")),
		service:  NewService(settings.Home, settings.Root, settings.Data),
		codex:    codex,
		vendors:  NewVendors(settings.Home, settings.Root, settings.Data),
		token:    hex.EncodeToString(secret),
		dist:     filepath.Join(settings.Root, "ai/agent-hub/dist"),
		stop:     make(chan struct{}),
	}
	s.actions = s.actionTable()
	if err := s.applyAll(); err != nil {
		s.startup = err.Error()
	}
	return s, nil
}

func (s *Server) applyAll() error {
	s.config.Lock()
	defer s.config.Unlock()
	if err := s.shared.Recover(); err != nil {
		return err
	}
	if err := s.settings.ConfigureGlobals(); err != nil {
		return err
	}
	if _, err := s.shared.Reconcile(); err != nil {
		return err
	}
	return s.settings.MaintainSync(false)
}

// Maintain applies outside edits every minute until Close.
func (s *Server) Maintain() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
			s.maintain()
		}
	}
}

func (s *Server) maintain() {
	err := s.applyAll()
	if err == nil {
		s.updates.Lock()
		err = s.vendors.CheckStale()
		s.updates.Unlock()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.maintenance = err.Error()
		return
	}
	s.maintenance = ""
	s.startup = ""
}

func (s *Server) Close() {
	close(s.stop)
	s.codex.Close()
	s.usage.Close()
}

type action func(body *jsondoc.Object) (any, error)

type done struct {
	OK bool `json:"ok"`
}

func (s *Server) actionTable() map[string]action {
	return map[string]action{
		"document/save": s.withConfig(func(body *jsondoc.Object) (any, error) {
			return s.settings.SaveDocument(body.String("id"), body.String("content"), body.String("revision"))
		}),
		"document/restore": s.withConfig(func(body *jsondoc.Object) (any, error) {
			return s.settings.Restore(body.String("backupId"), body.String("revision"))
		}),
		"skills/create": s.withConfig(func(body *jsondoc.Object) (any, error) {
			if err := s.settings.CreateSkill(body.String("name"), body.String("description"), body.String("content")); err != nil {
				return nil, err
			}
			return done{true}, s.settings.MaintainSync(true)
		}),
		"skills/toggle": s.withConfig(func(body *jsondoc.Object) (any, error) {
			enabled, err := enablement(body)
			if err != nil {
				return nil, err
			}
			if err := s.settings.ToggleSkill(body.String("id"), enabled); err != nil {
				return nil, err
			}
			return done{true}, s.settings.MaintainSync(true)
		}),
		"plugins/toggle": s.withConfig(s.togglePlugin),
		"project/select": s.withConfig(func(body *jsondoc.Object) (any, error) {
			return done{true}, s.settings.SelectProject(body.String("path"))
		}),
		"sync/preview": s.withConfig(func(*jsondoc.Object) (any, error) { return s.settings.SyncPreview() }),
		"sync/apply": s.withConfig(func(body *jsondoc.Object) (any, error) {
			count, err := s.settings.SyncApply(body.String("revision"))
			return map[string]any{"ok": true, "count": count}, err
		}),
		"shared/save": s.withConfig(func(body *jsondoc.Object) (any, error) {
			return s.shared.Save(body.Get("value"), body.String("revision"))
		}),
		"shared/import": s.withConfig(func(body *jsondoc.Object) (any, error) {
			return s.shared.Import(body.String("tool"), body.String("name"), body.String("revision"), body.String("sourceRevision"))
		}),
		"shared/sync":   s.withConfig(func(*jsondoc.Object) (any, error) { return s.shared.Reconcile() }),
		"vendors/check": s.withVendors(func(body *jsondoc.Object) (any, error) { return s.vendors.Check(body.String("name")) }),
		"vendors/preview": s.withVendors(func(body *jsondoc.Object) (any, error) {
			return s.vendors.Preview(body.String("name"), body.String("ref"))
		}),
		"vendors/apply": s.withVendors(func(body *jsondoc.Object) (any, error) {
			version, err := s.vendors.Apply(body.String("name"), body.String("id"))
			return map[string]any{"ok": true, "commit": version.Commit, "version": version.Version}, err
		}),
		"vendors/discard": s.withVendors(func(body *jsondoc.Object) (any, error) {
			s.vendors.Discard(body.String("name"))
			return done{true}, nil
		}),
		"vendors/native": s.withVendors(func(body *jsondoc.Object) (any, error) {
			results, err := s.vendors.SyncNative(body.String("name"))
			return map[string]any{"results": results}, err
		}),
	}
}

func (s *Server) withConfig(run action) action  { return locked(&s.config, run) }
func (s *Server) withVendors(run action) action { return locked(&s.updates, run) }

func locked(lock *sync.Mutex, run action) action {
	return func(body *jsondoc.Object) (any, error) {
		lock.Lock()
		defer lock.Unlock()
		return run(body)
	}
}

func enablement(body *jsondoc.Object) (bool, error) {
	enabled, ok := body.Get("enabled").(bool)
	if !ok {
		return false, errEnablement
	}
	return enabled, nil
}

func (s *Server) togglePlugin(body *jsondoc.Object) (any, error) {
	enabled, err := enablement(body)
	if err != nil {
		return nil, err
	}
	if err := s.settings.TogglePlugin(body.String("tool"), body.String("id"), enabled); err != nil {
		return nil, err
	}
	saved, err := s.settings.readState()
	if err != nil || !saved.Has("sync") {
		return done{true}, err
	}
	// A plugin can bring or remove skills, so enforce the shared set again.
	plan, err := s.settings.SyncPreview()
	if err != nil {
		return nil, err
	}
	_, err = s.settings.SyncApply(plan.Revision)
	return done{true}, err
}
