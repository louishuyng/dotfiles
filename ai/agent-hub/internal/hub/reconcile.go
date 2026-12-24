package hub

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

type fileChange struct {
	file   string
	before *string
	after  string
}

func (f fileChange) record() *jsondoc.Object {
	record := jsondoc.NewObject("file", f.file, "before", nil, "after", f.after)
	if f.before != nil {
		record.Set("before", *f.before)
	}
	return record
}

type nativePlan struct {
	changes []fileChange
	// receipt remembers what Agent Hub wrote, so later syncs touch nothing else.
	receipt *jsondoc.Object
	issues  []string
	matched int
}

func (s *Shared) plan(tool string, setup, previous *jsondoc.Object) (nativePlan, error) {
	var plan nativePlan
	owned, err := s.planServers(&plan, tool, setup, previous.Object("servers"))
	if err != nil {
		return plan, err
	}
	hooks := jsondoc.NewObject()
	if hookEventNames[tool] != nil && (len(setup.Array("hooks")) > 0 || previous.Object("hooks").Len() > 0) {
		if hooks, err = s.planHooks(&plan, tool, setup, previous.Object("hooks")); err != nil {
			return plan, err
		}
	}
	plan.receipt = jsondoc.NewObject("servers", owned, "hooks", hooks)
	return plan, nil
}

func (s *Shared) planServers(plan *nativePlan, tool string, setup, previous *jsondoc.Object) (*jsondoc.Object, error) {
	native, err := s.native(tool)
	if err != nil {
		return nil, err
	}
	shared := setup.Object("servers")
	servers := jsondoc.Clone(native.servers).(*jsondoc.Object)
	for name, written := range previous.All() {
		if shared.Object(name).IsTrue("enabled") {
			continue
		}
		if servers.Has(name) && !jsondoc.Equal(servers.Get(name), written) {
			return nil, fmt.Errorf("%s: managed server changed outside Agent Hub. Resolve it before removal.", name)
		}
		servers.Delete(name)
	}
	owned := jsondoc.NewObject()
	for _, name := range shared.Keys() {
		server := shared.Object(name)
		isForeign := servers.Has(name) && !previous.Has(name)
		if !server.IsTrue("enabled") {
			if isForeign {
				plan.issues = append(plan.issues, name+": disabled shared server still exists in native settings")
			}
			continue
		}
		wanted := exportServer(tool, server)
		if isForeign && !sameServer(tool, servers.Get(name), wanted) {
			return nil, fmt.Errorf("%s: conflicting native server. Import or rename it before sync.", name)
		}
		if servers.Has(name) && jsondoc.Equal(servers.Get(name), wanted) {
			plan.matched++
		}
		servers.Set(name, wanted)
		owned.Set(name, wanted)
	}
	if jsondoc.Equal(native.servers, servers) {
		return owned, nil
	}
	var next string
	if native.isTOML() {
		next, err = jsondoc.ReplaceMCPServers(orElse(native.raw, ""), servers)
	} else {
		next, err = jsondoc.Edit(orElse(native.raw, "{}"), native.section, servers)
	}
	plan.changes = append(plan.changes, fileChange{native.file, native.raw, next})
	return owned, err
}

func sameServer(tool string, native, wanted any) bool {
	current, err := importServer(tool, native)
	if err != nil {
		return false
	}
	shared, err := importServer(tool, wanted)
	return err == nil && jsondoc.Equal(current, shared)
}

func (s *Shared) planHooks(plan *nativePlan, tool string, setup, previous *jsondoc.Object) (*jsondoc.Object, error) {
	id := s.config.register(s.config.hookFile(tool)).ID
	doc, target, err := s.config.resolveDocument(id)
	if err != nil {
		return nil, err
	}
	raw, err := readOptional(target)
	if err != nil {
		return nil, err
	}
	settings, err := jsondoc.ParseObject(orElse(raw, "{}"))
	if err != nil {
		return nil, err
	}
	events, err := section(settings, "hooks")
	if err != nil {
		return nil, errors.New("Native hooks must be an event object.")
	}
	next := jsondoc.Clone(events).(*jsondoc.Object)
	owned, err := s.replaceHooks(tool, setup, previous, next)
	if err != nil {
		return nil, err
	}
	applyTo := func(text string) (string, error) {
		text, err := jsondoc.Edit(text, []string{"hooks"}, next)
		if err == nil && tool == "cursor" {
			text, err = jsondoc.Edit(text, []string{"version"}, int64(1))
		}
		return text, err
	}
	after, err := applyTo(orElse(raw, "{}"))
	if err != nil {
		return nil, err
	}
	if !sameContent(&after, raw) {
		// Gemini keeps servers and hooks in one file.
		at := slices.IndexFunc(plan.changes, func(change fileChange) bool { return change.file == target })
		if at < 0 {
			plan.changes = append(plan.changes, fileChange{target, raw, after})
		} else if plan.changes[at].after, err = applyTo(plan.changes[at].after); err != nil {
			return nil, err
		}
	}
	if doc.source == target {
		return owned, nil
	}
	sourceRaw, err := readOptional(doc.source)
	if err != nil {
		return nil, err
	}
	if doc.section != "" {
		after = jsondoc.Pretty(next) + "\n"
	}
	if !sameContent(&after, sourceRaw) {
		plan.changes = append(plan.changes, fileChange{doc.source, sourceRaw, after})
	}
	return owned, nil
}

// replaceHooks removes the entries of the last sync from events and adds the current ones.
func (s *Shared) replaceHooks(tool string, setup, previous, events *jsondoc.Object) (*jsondoc.Object, error) {
	entriesOf := func(event string) ([]any, error) {
		entries, isList := events.Get(event).([]any)
		if events.Get(event) != nil && !isList {
			return nil, errors.New("Native hook event must contain an array.")
		}
		return entries, nil
	}
	for event := range previous.All() {
		entries, err := entriesOf(event)
		if err != nil {
			return nil, err
		}
		for _, written := range previous.Array(event) {
			at := slices.IndexFunc(entries, func(entry any) bool { return jsondoc.Equal(entry, written) })
			if at >= 0 {
				entries = slices.Delete(entries, at, at+1)
				events.Set(event, entries)
			}
		}
	}
	owned := jsondoc.NewObject()
	for _, hook := range hooksOf(setup) {
		event := hookEventNames[tool][hook.String("event")]
		if event == "" || !enabledFor(hook, tool) {
			continue
		}
		entries, err := entriesOf(event)
		if err != nil {
			return nil, err
		}
		entry := s.hookEntry(tool, hook)
		events.Set(event, append(entries, entry))
		owned.Set(event, append(owned.Array(event), entry))
	}
	return owned, nil
}

// Reconcile writes the shared setup to every agent whose native file allows it.
func (s *Shared) Reconcile() (SharedState, error) {
	if err := s.Recover(); err != nil {
		return SharedState{}, err
	}
	if !exists(s.file) {
		return s.Snapshot()
	}
	setup, _, err := s.source()
	if err != nil {
		return SharedState{}, err
	}
	receiptRaw, err := readOptional(s.receipt)
	if err != nil {
		return SharedState{}, err
	}
	receipt, err := jsondoc.ParseObject(orElse(receiptRaw, "{}"))
	if err != nil {
		return SharedState{}, err
	}
	previous := jsondoc.Clone(receipt)
	var changes []fileChange
	for _, tool := range s.tools() {
		if !tool.Available || !tool.MCP {
			continue
		}
		plan, err := s.plan(tool.ID, setup, receipt.Object(tool.ID))
		if err != nil {
			// The snapshot reports this agent; the others still get their update.
			continue
		}
		changes = append(changes, plan.changes...)
		receipt.Set(tool.ID, plan.receipt)
	}
	if !jsondoc.Equal(previous, receipt) {
		changes = append(changes, fileChange{s.receipt, receiptRaw, jsondoc.Pretty(receipt) + "\n"})
	}
	if len(changes) > 0 {
		if err := s.transaction(changes); err != nil {
			return SharedState{}, err
		}
		s.config.forgetNative()
	}
	if err := s.writeGrokRules(setup); err != nil {
		return SharedState{}, err
	}
	return s.Snapshot()
}

// writeGrokRules copies context hooks to a rules file, because Grok ignores hook output.
func (s *Shared) writeGrokRules(setup *jsondoc.Object) error {
	if !slices.ContainsFunc(s.tools(), func(t sharedTool) bool { return t.ID == "grok-build" && t.Available }) {
		return nil
	}
	file := s.config.home(".grok/rules/agent-hub.md")
	var parts []string
	for _, hook := range hooksOf(setup) {
		if !isContextHook(hook) || !enabledFor(hook, "grok-build") {
			continue
		}
		context, err := readContext(s.config.ai(""), hook)
		if err != nil {
			return err
		}
		parts = append(parts, context.content)
	}
	if len(parts) == 0 {
		return removeFile(file)
	}
	body := strings.Join(parts, "\n\n") + "\n"
	current, err := readOptional(file)
	if err != nil || sameContent(current, &body) {
		return err
	}
	return s.config.write(file, body)
}

// transaction writes all files or none. The journal lets the next start undo a crash.
func (s *Shared) transaction(changes []fileChange) error {
	if exists(s.journal) {
		return errors.New("An interrupted shared sync needs recovery before saving.")
	}
	records := make([]any, len(changes))
	for i, change := range changes {
		records[i] = change.record()
	}
	journal := jsondoc.Pretty(jsondoc.NewObject("changes", records)) + "\n"
	backup := filepath.Join(s.config.Data, "shared-backups", fmt.Sprintf("%d-%s.json", time.Now().UnixMilli(), newID()))
	if err := s.config.write(backup, journal); err != nil {
		return err
	}
	if err := s.config.write(s.journal, journal); err != nil {
		return err
	}
	if err := s.writeAll(changes); err != nil {
		return errors.Join(err, s.Recover())
	}
	return removeFile(s.journal)
}

func (s *Shared) writeAll(changes []fileChange) error {
	for _, change := range changes {
		current, err := readOptional(change.file)
		if err != nil {
			return err
		}
		if !sameContent(current, change.before) {
			return errors.New("Configuration changed during sync. Refresh and retry.")
		}
		if err := s.config.write(change.file, change.after); err != nil {
			return err
		}
	}
	return nil
}

// Recover undoes an interrupted sync, unless a file changed since.
func (s *Shared) Recover() error {
	raw, err := readOptional(s.journal)
	if err != nil || raw == nil || *raw == "" {
		return err
	}
	journal, err := jsondoc.ParseObject(*raw)
	if err != nil {
		return err
	}
	allowed, err := s.recoverable()
	if err != nil {
		return err
	}
	var changes []fileChange
	for _, item := range journal.Array("changes") {
		record, _ := item.(*jsondoc.Object)
		change := fileChange{file: record.String("file"), after: record.String("after")}
		if before, ok := record.Get("before").(string); ok {
			change.before = &before
		}
		if !slices.Contains(allowed, change.file) {
			return errors.New("Invalid shared sync recovery target.")
		}
		current, err := readOptional(change.file)
		if err != nil {
			return err
		}
		if !sameContent(current, change.before) && !sameContent(current, &change.after) {
			return errors.New("Recovery stopped: a configuration changed after interrupted sync. Preserve the private journal and repair it manually.")
		}
		changes = append(changes, change)
	}
	for _, change := range slices.Backward(changes) {
		if change.before == nil {
			err = removeFile(change.file)
		} else {
			err = s.config.write(change.file, *change.before)
		}
		if err != nil {
			return err
		}
	}
	return removeFile(s.journal)
}

func (s *Shared) recoverable() ([]string, error) {
	allowed := []string{s.file, s.receipt}
	for _, adapter := range adapters {
		file, err := s.target(adapter.path)
		if err != nil {
			return nil, err
		}
		allowed = append(allowed, file)
		if hookEventNames[adapter.tool] == nil {
			continue
		}
		doc, target, err := s.config.resolveDocument(s.config.register(s.config.hookFile(adapter.tool)).ID)
		if err != nil {
			return nil, err
		}
		allowed = append(allowed, target, doc.source)
	}
	return allowed, nil
}
