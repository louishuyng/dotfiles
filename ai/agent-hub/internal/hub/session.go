package hub

import (
	"maps"
	"slices"
	"time"
)

type usageTokens struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
	Reasoning  float64 `json:"reasoning"`
}

type usageTotals struct {
	usageTokens
	Turns       float64  `json:"turns"`
	ToolCalls   float64  `json:"toolCalls"`
	Errors      float64  `json:"errors"`
	Compactions float64  `json:"compactions"`
	Cost        *float64 `json:"cost"`
}

// usageEvent is one response, turn, tool call, error or compaction.
type usageEvent struct {
	usageTotals
	Timestamp string `json:"timestamp"`
	Model     string `json:"model"`
	// Canonical marks per-response accounting, which replaces cumulative counters.
	Canonical bool   `json:"canonical,omitzero"`
	ID        string `json:"id"`
}

// session is the cached summary of one history file. It holds no prompts or responses.
type session struct {
	Agent        string                 `json:"agent"`
	ID           string                 `json:"id"`
	Project      string                 `json:"project"`
	Model        string                 `json:"model"`
	StartedAt    string                 `json:"startedAt"`
	UpdatedAt    string                 `json:"updatedAt"`
	Context      *float64               `json:"context"`
	PeakContext  *float64               `json:"peakContext"`
	ContextLimit *float64               `json:"contextLimit"`
	Subagent     bool                   `json:"subagent"`
	Items        map[string]*usageEvent `json:"items"`
	Events       map[string]*usageEvent `json:"events"`
	Previous     usageTokens            `json:"previous"`
	Errors       int                    `json:"errors"`
	Imported     bool                   `json:"imported,omitzero"`
}

func newSession(agent, id string) *session {
	return &session{Agent: agent, ID: id, Model: "Unknown", Items: map[string]*usageEvent{}, Events: map[string]*usageEvent{}}
}

func isTimestamp(text string) bool {
	_, err := time.Parse(time.RFC3339Nano, text)
	return err == nil
}

// tokens normalises the field names of each agent. Input always includes cached tokens.
func (u *tokenUsage) tokens(agent string) usageTokens {
	count := func(numbers ...looseNumber) float64 { return max(0, first(numbers...).value) }
	used := usageTokens{
		Input:      count(u.InputTokens, u.Input),
		Output:     count(u.OutputTokens, u.Output),
		CacheRead:  count(u.CachedInput, u.CacheReadInput, u.Cache.value.Read, u.CacheRead),
		CacheWrite: count(u.CacheWriteInput, u.CacheCreation, u.Cache.value.Write, u.CacheWrite),
		Reasoning:  count(u.ReasoningOutput, u.Reasoning, u.OutputDetails.value.Reasoning),
	}
	if agent != "codex" {
		used.Input += used.CacheRead + used.CacheWrite
	}
	return used
}

func (u usageTokens) combine(other usageTokens, with func(a, b float64) float64) usageTokens {
	return usageTokens{
		Input:      with(u.Input, other.Input),
		Output:     with(u.Output, other.Output),
		CacheRead:  with(u.CacheRead, other.CacheRead),
		CacheWrite: with(u.CacheWrite, other.CacheWrite),
		Reasoning:  with(u.Reasoning, other.Reasoning),
	}
}

func (u usageTokens) since(previous usageTokens) usageTokens {
	return u.combine(previous, func(now, before float64) float64 { return max(0, now-before) })
}

func (t *usageTotals) add(other *usageTotals) {
	t.usageTokens = t.combine(other.usageTokens, func(a, b float64) float64 { return a + b })
	t.Turns += other.Turns
	t.ToolCalls += other.ToolCalls
	t.Errors += other.Errors
	t.Compactions += other.Compactions
	if other.Cost != nil {
		total := *other.Cost
		if t.Cost != nil {
			total += *t.Cost
		}
		t.Cost = &total
	}
}

// usage records one response. Streaming repeats it with growing counts, so the largest wins.
func (s *session) usage(id, at string, used usageTokens, cost *float64, canonical bool) {
	if !isTimestamp(at) {
		return
	}
	item := s.Items[id]
	if item == nil {
		item = &usageEvent{Timestamp: at, ID: id}
		s.Items[id] = item
	}
	item.usageTokens = item.combine(used, func(a, b float64) float64 { return max(a, b) })
	item.Model = s.Model
	item.Canonical = canonical
	if cost != nil {
		item.Cost = cost
	}
}

func (s *session) event(id, at string, totals usageTotals) {
	if isTimestamp(at) {
		s.Events[id] = &usageEvent{usageTotals: totals, Timestamp: at, Model: s.Model, ID: id}
	}
}

func (s *session) observeContext(size looseNumber) {
	if !size.set {
		return
	}
	current := max(0, size.value)
	peak := current
	if s.PeakContext != nil {
		peak = max(peak, *s.PeakContext)
	}
	s.Context = &current
	s.PeakContext = &peak
}

// counted returns the events that make up a session's usage, in a stable order.
func (s *session) counted() []*usageEvent {
	firstCanonical := ""
	for _, item := range s.Items {
		if item.Canonical && (firstCanonical == "" || item.Timestamp < firstCanonical) {
			firstCanonical = item.Timestamp
		}
	}
	var events []*usageEvent
	for _, id := range slices.Sorted(maps.Keys(s.Items)) {
		item := s.Items[id]
		// Codex used cumulative counters before it recorded each response.
		if s.Agent != "codex" || firstCanonical == "" || item.Canonical || item.Timestamp < firstCanonical {
			events = append(events, item)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(s.Events)) {
		events = append(events, s.Events[id])
	}
	return events
}
