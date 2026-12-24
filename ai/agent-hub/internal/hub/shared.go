package hub

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"dotfiles/agent-hub/internal/jsondoc"
)

// binaryPath is where the bootstrap installs this program, relative to the home folder.
const binaryPath = ".local/bin/agent-hub"

// Shared copies one set of MCP servers and hooks to every agent.
type Shared struct {
	config  *Config
	file    string
	receipt string
	journal string
	// tools is replaced in tests.
	tools func() []sharedTool
}

type sharedTool struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Available    bool   `json:"available"`
	MCP          bool   `json:"mcp"`
	Hooks        bool   `json:"hooks"`
	CommandHooks bool   `json:"commandHooks"`
}

// Target is the sync result of one agent.
type Target struct {
	sharedTool
	Status  string   `json:"status"`
	Issues  []string `json:"issues"`
	Notes   []string `json:"notes"`
	Extra   []string `json:"extra"`
	Matched int      `json:"matched"`
}

// Import is a native server that the shared setup could adopt.
type Import struct {
	Tool     string `json:"tool"`
	Name     string `json:"name"`
	Revision string `json:"revision"`
}

type ContextView struct {
	Path       string `json:"path,omitempty"`
	Content    string `json:"content,omitempty"`
	DocumentID string `json:"documentId,omitempty"`
	Error      string `json:"error,omitempty"`
}

type SkillView struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SharedState struct {
	Value    *jsondoc.Object        `json:"value"`
	Revision string                 `json:"revision"`
	Path     string                 `json:"path"`
	Targets  []Target               `json:"targets"`
	Imports  []Import               `json:"imports"`
	Contexts map[string]ContextView `json:"contexts"`
	Skills   []SkillView            `json:"skills"`
	Pending  bool                   `json:"pending"`
}

func NewShared(config *Config) *Shared {
	s := &Shared{
		config:  config,
		file:    config.ai("config/shared-setup.json"),
		receipt: filepath.Join(config.Data, "shared-receipt.json"),
		journal: filepath.Join(config.Data, "shared-pending.json"),
	}
	s.tools = s.detectTools
	return s
}

func (s *Shared) detectTools() []sharedTool {
	tools := make([]sharedTool, len(definitions))
	for i, d := range definitions {
		_, hasMCP := adapterFor(d.id)
		tools[i] = sharedTool{d.id, d.name, d.available(s.config.Home), hasMCP, slices.Contains(contextTools, d.id), hookEventNames[d.id] != nil}
	}
	return tools
}

func (s *Shared) source() (*jsondoc.Object, string, error) {
	folder := filepath.Dir(s.file)
	if real, err := filepath.EvalSymlinks(folder); err != nil {
		return nil, "", err
	} else if real != folder || realOr(s.file, s.file) != s.file {
		return nil, "", errors.New("Shared source must be a real file inside dotfiles/ai/config.")
	}
	raw, err := readOptional(s.file)
	if err != nil {
		return nil, "", err
	}
	if raw == nil {
		return jsondoc.NewObject("servers", jsondoc.NewObject(), "hooks", []any{}), hash(""), nil
	}
	value, err := jsondoc.ParseObject(*raw)
	if err != nil {
		return nil, "", err
	}
	setup, err := validateSetup(value)
	return setup, hash(*raw), err
}

// target resolves a native file and refuses a symlink that leaves the agent's folder.
func (s *Shared) target(relative string) (string, error) {
	file := s.config.home(relative)
	real, err := resolve(file)
	if err != nil {
		return "", err
	}
	isAllowed := real == file
	// Claude keeps mixed private settings directly in the home folder.
	if relative != ".claude.json" {
		isAllowed = insideAny([]string{filepath.Dir(file), s.config.ai(""), filepath.Join(s.config.Root, "opencode"), filepath.Join(s.config.Root, "pi")}, real)
	}
	if !isAllowed {
		return "", errors.New("Configuration symlink leaves its managed root.")
	}
	return real, nil
}

type nativeSetup struct {
	adapter
	file    string
	raw     *string
	value   *jsondoc.Object
	servers *jsondoc.Object
}

func (s *Shared) native(tool string) (nativeSetup, error) {
	adapter, _ := adapterFor(tool)
	native := nativeSetup{adapter: adapter}
	var err error
	if native.file, err = s.target(adapter.path); err != nil {
		return native, err
	}
	if native.raw, err = readOptional(native.file); err != nil {
		return native, err
	}
	if adapter.isTOML() {
		native.value, err = jsondoc.ParseTOML(orElse(native.raw, ""))
	} else {
		native.value, err = jsondoc.ParseObject(orElse(native.raw, "{}"))
	}
	if err != nil {
		return native, errors.New("Native configuration has invalid syntax. Repair it before syncing.")
	}
	native.servers, err = section(native.value, adapter.section...)
	return native, err
}

func section(value *jsondoc.Object, path ...string) (*jsondoc.Object, error) {
	for _, key := range path {
		next := value.Get(key)
		if next == nil {
			return jsondoc.NewObject(), nil
		}
		object, ok := next.(*jsondoc.Object)
		if !ok {
			return nil, errors.New("Native configuration section must be an object.")
		}
		value = object
	}
	return value, nil
}

func (s *Shared) Snapshot() (SharedState, error) {
	setup, revision, err := s.source()
	if err != nil {
		return SharedState{}, err
	}
	receipt, err := readObject(s.receipt)
	if err != nil {
		return SharedState{}, err
	}
	state := SharedState{Value: setup, Revision: revision, Path: s.file, Imports: []Import{}, Skills: []SkillView{}}
	for _, tool := range s.tools() {
		target, imports := s.inspect(tool, setup, receipt.Object(tool.ID))
		state.Targets = append(state.Targets, target)
		state.Imports = append(state.Imports, imports...)
	}
	state.Contexts = s.contexts(setup)
	library, err := s.config.library()
	if err != nil && !isMissing(err) {
		return SharedState{}, err
	}
	for _, skill := range library.Skills {
		state.Skills = append(state.Skills, SkillView{skill.Name, skill.Description})
	}
	state.Pending = exists(s.journal)
	return state, nil
}

func (s *Shared) inspect(tool sharedTool, setup, previous *jsondoc.Object) (Target, []Import) {
	target := Target{sharedTool: tool, Status: "synced", Issues: []string{}, Notes: []string{}, Extra: []string{}}
	if !tool.Available {
		target.Status = "not-installed"
		return target, nil
	}
	var imports []Import
	if tool.MCP {
		native, err := s.native(tool.ID)
		if err == nil {
			imports = target.listExtras(native.servers, setup.Object("servers"))
			err = s.compare(&target, setup, previous)
		}
		if err != nil {
			target.Status = "error"
			target.Issues = append(target.Issues, err.Error())
		}
	} else {
		target.Status = "unsupported"
	}
	hasContext := false
	for _, hook := range hooksOf(setup) {
		if !enabledFor(hook, tool.ID) {
			continue
		}
		event := hook.String("event")
		isSupported := hookEventNames[tool.ID][event] != ""
		if isContextHook(hook) {
			hasContext = true
			isSupported = slices.Contains(contextTools, tool.ID)
		}
		if !isSupported {
			target.Notes = append(target.Notes, hook.String("id")+": "+event+" has no equivalent native event")
		}
	}
	if hasContext && slices.Contains(contextTools, tool.ID) && hookEventNames[tool.ID] == nil {
		if issue := s.extensionIssue(tool.ID); issue != "" {
			target.Issues = append(target.Issues, issue)
		}
	}
	if target.Status == "synced" && len(target.Issues) > 0 {
		target.Status = "drift"
	}
	return target, imports
}

func (t *Target) listExtras(native, shared *jsondoc.Object) []Import {
	var imports []Import
	for name, value := range native.All() {
		if shared.Has(name) {
			continue
		}
		t.Extra = append(t.Extra, name)
		if _, err := importServer(t.ID, value); err != nil {
			t.Notes = append(t.Notes, name+": native-only options require manual setup")
			continue
		}
		imports = append(imports, Import{t.ID, name, hash(jsondoc.Stringify(value))})
	}
	return imports
}

func (s *Shared) compare(target *Target, setup, previous *jsondoc.Object) error {
	plan, err := s.plan(target.ID, setup, previous)
	if err != nil {
		return err
	}
	target.Matched = plan.matched
	target.Issues = append(target.Issues, plan.issues...)
	if len(plan.changes) > 0 || len(target.Issues) > 0 {
		target.Status = "drift"
	}
	return nil
}

func (s *Shared) contexts(setup *jsondoc.Object) map[string]ContextView {
	views := map[string]ContextView{}
	for _, hook := range hooksOf(setup) {
		if !isContextHook(hook) {
			continue
		}
		id := hook.String("id")
		context, err := readContext(s.config.ai(""), hook)
		if err != nil {
			views[id] = ContextView{Error: "Context source could not be read. Check the selected skill or source file."}
			continue
		}
		view := ContextView{Path: context.path, Content: context.content}
		if !hook.Has("text") {
			view.DocumentID = "hook-context:" + id
			s.config.register(Document{ID: view.DocumentID, Name: id + " hook context", Tool: "shared", Path: context.path, Kind: "hook-source", format: "skill"})
		}
		views[id] = view
	}
	return views
}

// extensionIssue checks the agents that load context through a registered extension.
func (s *Shared) extensionIssue(tool string) string {
	const unknown = "Shared context adapter could not be checked."
	if tool == "opencode" {
		native, err := s.native(tool)
		if err != nil {
			return unknown
		}
		wanted := s.config.ai("plugins/opencode/shared-hooks")
		if slices.ContainsFunc(native.value.Array("plugins"), func(p any) bool { return packageOf(p) == wanted }) {
			return ""
		}
		return "Shared context plugin is not registered. Restart Agent Hub to apply repository configuration."
	}
	file, err := s.target(".pi/agent/settings.json")
	if err != nil {
		return unknown
	}
	settings, err := readObject(file)
	if err != nil {
		return unknown
	}
	if slices.Contains(settings.Array("extensions"), any(s.config.ai("hooks/pi-extension.ts"))) {
		return ""
	}
	return "Shared context extension is not registered. Restart Agent Hub to apply repository configuration."
}

func (s *Shared) Save(value any, revision string) (SharedState, error) {
	setup, err := validateSetup(value)
	if err != nil {
		return SharedState{}, err
	}
	_, current, err := s.source()
	if err != nil {
		return SharedState{}, err
	}
	if current != revision {
		return SharedState{}, errors.New("Shared setup changed. Reload before saving.")
	}
	for _, hook := range hooksOf(setup) {
		if isContextHook(hook) {
			if _, err := readContext(s.config.ai(""), hook); err != nil {
				return SharedState{}, err
			}
		}
	}
	before, err := readOptional(s.file)
	if err != nil {
		return SharedState{}, err
	}
	if err := s.transaction([]fileChange{{s.file, before, jsondoc.Pretty(setup) + "\n"}}); err != nil {
		return SharedState{}, err
	}
	if err := os.Chmod(s.file, 0o600); err != nil {
		return SharedState{}, err
	}
	return s.Reconcile()
}

func (s *Shared) Import(tool, name, revision, sourceRevision string) (SharedState, error) {
	if _, known := adapterFor(tool); !known || !identifier.MatchString(name) {
		return SharedState{}, errors.New("Unknown server import.")
	}
	setup, current, err := s.source()
	if err != nil {
		return SharedState{}, err
	}
	if current != sourceRevision {
		return SharedState{}, errors.New("Shared setup changed. Reload before importing.")
	}
	if setup.Object("servers").Has(name) {
		return SharedState{}, errors.New("A shared server already has this name. Rename one before importing.")
	}
	native, err := s.native(tool)
	if err != nil {
		return SharedState{}, err
	}
	if !native.servers.Has(name) || hash(jsondoc.Stringify(native.servers.Get(name))) != revision {
		return SharedState{}, errors.New("Native server changed. Reload before importing.")
	}
	server, err := importServer(tool, native.servers.Get(name))
	if err != nil {
		return SharedState{}, err
	}
	setup.Object("servers").Set(name, server)
	return s.Save(setup, current)
}
