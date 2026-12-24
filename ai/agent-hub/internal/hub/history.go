package hub

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strconv"
	"strings"
	"time"
)

// Session logs change shape between agent versions. These types skip a value of an
// unexpected kind instead of rejecting the whole record.

type looseText string

func (t *looseText) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	if in.PeekKind() != '"' {
		return in.SkipValue()
	}
	token, err := in.ReadToken()
	if err == nil {
		*t = looseText(token.String())
	}
	return err
}

// looseNumber is nil-able through its set flag: a missing count differs from zero.
type looseNumber struct {
	value float64
	set   bool
}

func (n *looseNumber) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	if in.PeekKind() != '0' {
		return in.SkipValue()
	}
	token, err := in.ReadToken()
	if err != nil {
		return err
	}
	value, err := token.Float()
	*n = looseNumber{value, err == nil}
	return nil
}

func (n looseNumber) text() string {
	if !n.set {
		return ""
	}
	return strconv.FormatFloat(n.value, 'f', -1, 64)
}

func (n looseNumber) pointer() *float64 {
	if !n.set || n.value == 0 {
		return nil
	}
	return &n.value
}

func first(numbers ...looseNumber) looseNumber {
	for _, number := range numbers {
		if number.set {
			return number
		}
	}
	return looseNumber{}
}

// looseFlag is true for anything JavaScript calls truthy, objects included.
type looseFlag bool

func (f *looseFlag) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	value, err := in.ReadValue()
	switch string(value) {
	case "", "null", "false", "0", `""`:
		*f = false
	default:
		*f = true
	}
	return err
}

type loose[T any] struct{ value T }

func (l *loose[T]) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	if in.PeekKind() != '{' {
		return in.SkipValue()
	}
	return json.UnmarshalDecode(in, &l.value)
}

// looseTime holds an ISO timestamp; some records store milliseconds instead.
type looseTime string

func (t *looseTime) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	switch in.PeekKind() {
	case '"':
		return (*looseText)(t).UnmarshalJSONFrom(in)
	case '0':
		var milliseconds looseNumber
		err := milliseconds.UnmarshalJSONFrom(in)
		*t = looseTime(isoTime(time.UnixMilli(int64(milliseconds.value))))
		return err
	}
	return in.SkipValue()
}

type tokenUsage struct {
	CachedInput     looseNumber `json:"cached_input_tokens"`
	CacheReadInput  looseNumber `json:"cache_read_input_tokens"`
	CacheWriteInput looseNumber `json:"cache_write_input_tokens"`
	CacheCreation   looseNumber `json:"cache_creation_input_tokens"`
	Cache           loose[struct {
		Read  looseNumber `json:"read"`
		Write looseNumber `json:"write"`
	}] `json:"cache"`
	CacheRead       looseNumber `json:"cacheRead"`
	CacheWrite      looseNumber `json:"cacheWrite"`
	InputTokens     looseNumber `json:"input_tokens"`
	Input           looseNumber `json:"input"`
	OutputTokens    looseNumber `json:"output_tokens"`
	Output          looseNumber `json:"output"`
	ReasoningOutput looseNumber `json:"reasoning_output_tokens"`
	Reasoning       looseNumber `json:"reasoning"`
	OutputDetails   loose[struct {
		Reasoning looseNumber `json:"reasoning_tokens"`
	}] `json:"output_tokens_details"`
	Cost loose[struct {
		Total looseNumber `json:"total"`
	}] `json:"cost"`
}

// present wraps a value whose absence matters.
type present[T any] struct {
	value T
	set   bool
}

func (p *present[T]) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	if in.PeekKind() != '{' {
		return in.SkipValue()
	}
	p.set = true
	return json.UnmarshalDecode(in, &p.value)
}

type contentBlock struct {
	Type      looseText `json:"type"`
	ID        looseText `json:"id"`
	CallID    looseText `json:"callID"`
	ToolUseID looseText `json:"tool_use_id"`
	IsError   looseFlag `json:"is_error"`
	State     loose[struct {
		Status looseText `json:"status"`
	}] `json:"state"`
}

type messageContent struct {
	isText bool
	blocks []contentBlock
}

func (c *messageContent) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	switch in.PeekKind() {
	case '"':
		c.isText = true
	case '[':
		var blocks []loose[contentBlock]
		if err := json.UnmarshalDecode(in, &blocks); err != nil {
			return err
		}
		for _, block := range blocks {
			c.blocks = append(c.blocks, block.value)
		}
		return nil
	}
	return in.SkipValue()
}

func (c messageContent) has(kind looseText) bool {
	for _, block := range c.blocks {
		if block.Type == kind {
			return true
		}
	}
	return false
}

// historyRecord covers the fields Agent Hub reads from Codex, Claude and Pi session logs.
type historyRecord struct {
	Type      looseText   `json:"type"`
	Subtype   looseText   `json:"subtype"`
	Timestamp looseTime   `json:"timestamp"`
	Ordinal   looseNumber `json:"ordinal"`
	ID        looseText   `json:"id"`
	UUID      looseText   `json:"uuid"`
	Cwd       looseText   `json:"cwd"`
	ModelID   looseText   `json:"modelId"`

	IsSidechain    looseFlag `json:"isSidechain"`
	IsMeta         looseFlag `json:"isMeta"`
	AgentID        looseText `json:"agentId"`
	SessionID      looseText `json:"sessionId"`
	SnakeSessionID looseText `json:"session_id"`

	Message loose[struct {
		ID      looseText           `json:"id"`
		Role    looseText           `json:"role"`
		Model   looseText           `json:"model"`
		IsError looseFlag           `json:"isError"`
		Usage   present[tokenUsage] `json:"usage"`
		Content messageContent      `json:"content"`
	}] `json:"message"`

	Payload loose[codexPayload] `json:"payload"`
}

type codexPayload struct {
	Type          looseText   `json:"type"`
	ID            looseText   `json:"id"`
	Cwd           looseText   `json:"cwd"`
	ContextWindow looseNumber `json:"context_window"`
	Source        loose[struct {
		Subagent looseFlag `json:"subagent"`
	}] `json:"source"`
	ThreadSource looseText           `json:"thread_source"`
	Originator   looseText           `json:"originator"`
	Model        looseText           `json:"model"`
	TurnID       looseText           `json:"turn_id"`
	ResponseID   looseText           `json:"response_id"`
	CallID       looseText           `json:"call_id"`
	Usage        present[tokenUsage] `json:"usage"`
	Info         loose[struct {
		Total         present[tokenUsage] `json:"total_token_usage"`
		Last          loose[tokenUsage]   `json:"last_token_usage"`
		ContextWindow looseNumber         `json:"model_context_window"`
	}] `json:"info"`
}

var lenient = json.JoinOptions(jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))

// orText returns the first set value, for use in an event ID.
func orText(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return "undefined"
}

func (s *session) consume(line []byte) error {
	var record historyRecord
	if err := json.Unmarshal(line, &record, lenient); err != nil {
		return err
	}
	at := string(record.Timestamp)
	if isTimestamp(at) {
		if s.StartedAt == "" {
			s.StartedAt = at
		}
		s.UpdatedAt = max(s.UpdatedAt, at)
	}
	switch s.Agent {
	case "codex":
		s.consumeCodex(&record, at)
	case "claude":
		s.consumeClaude(&record, at)
	case "pi":
		s.consumePi(&record, at)
	}
	return nil
}

func (s *session) consumeCodex(record *historyRecord, at string) {
	p := &record.Payload.value
	ordinal := record.Ordinal.text()
	switch record.Type {
	case "session_meta":
		s.ID = orKeep(p.ID, s.ID)
		s.Project = string(p.Cwd)
		s.ContextLimit = p.ContextWindow.pointer()
		s.Subagent = bool(p.Source.value.Subagent) || p.ThreadSource == "subagent"
		originator := strings.ToLower(string(p.Originator))
		s.Imported = strings.Contains(originator, "claude") || strings.Contains(originator, "import")
	case "turn_context":
		s.Model = orKeep(p.Model, s.Model)
		s.event("turn:"+orText(string(p.TurnID)), at, usageTotals{Turns: 1})
	case "token_usage_record":
		if p.Usage.set {
			s.usage("response:"+orText(string(p.ResponseID), ordinal), at, p.Usage.value.tokens("codex"), nil, true)
			s.observeContext(p.Usage.value.InputTokens)
		}
	case "response_item":
		if p.Type == "function_call" || p.Type == "custom_tool_call" {
			s.event("tool:"+orText(string(p.CallID), ordinal, at), at, usageTotals{ToolCalls: 1})
		}
	case "compacted":
		s.event("compact:"+at, at, usageTotals{Compactions: 1})
	case "event_msg":
		s.consumeCodexEvent(p, ordinal, at)
	}
}

func (s *session) consumeCodexEvent(p *codexPayload, ordinal, at string) {
	switch p.Type {
	case "context_compacted":
		s.event("compact:"+at, at, usageTotals{Compactions: 1})
	case "error":
		s.event("error:"+at, at, usageTotals{Errors: 1})
	case "token_count":
		info := &p.Info.value
		if !info.Total.set {
			return
		}
		total := info.Total.value.tokens("codex")
		s.usage("fallback:"+orText(ordinal, at), at, total.since(s.Previous), nil, false)
		s.Previous = total
		s.observeContext(info.Last.value.InputTokens)
		if limit := info.ContextWindow.pointer(); limit != nil {
			s.ContextLimit = limit
		}
	}
}

func (s *session) consumeClaude(record *historyRecord, at string) {
	const sidechain = "subagent:"
	s.Subagent = s.Subagent || bool(record.IsSidechain)
	if s.Subagent {
		s.ID = sidechain + orKeep(record.AgentID, strings.TrimPrefix(s.ID, sidechain))
	} else {
		s.ID = orKeep(record.SessionID, orKeep(record.SnakeSessionID, s.ID))
	}
	s.Project = orKeep(record.Cwd, s.Project)
	message := &record.Message.value
	s.Model = orKeep(message.Model, s.Model)
	if message.Usage.set && message.ID != "" {
		used := message.Usage.value.tokens("claude")
		s.usage("response:"+string(message.ID), at, used, nil, true)
		s.observeContext(looseNumber{used.Input, true})
	}
	content := message.Content
	isPrompt := content.isText || content.has("text") && !content.has("tool_result")
	if record.Type == "user" && !bool(record.IsMeta) && isPrompt {
		s.event("turn:"+orText(string(record.UUID), at), at, usageTotals{Turns: 1})
	}
	for _, block := range content.blocks {
		if block.Type == "tool_use" {
			s.event("tool:"+orText(string(block.ID)), at, usageTotals{ToolCalls: 1})
		}
		if block.Type == "tool_result" && bool(block.IsError) {
			s.event("error:"+orText(string(block.ToolUseID)), at, usageTotals{Errors: 1})
		}
	}
	if record.Type == "system" && record.Subtype == "compact_boundary" {
		s.event("compact:"+orText(string(record.UUID), at), at, usageTotals{Compactions: 1})
	}
}

func (s *session) consumePi(record *historyRecord, at string) {
	id := orText(string(record.ID))
	switch record.Type {
	case "session":
		s.ID = orKeep(record.ID, s.ID)
		s.Project = string(record.Cwd)
	case "model_change":
		s.Model = orKeep(record.ModelID, s.Model)
	case "compaction":
		s.event("compact:"+id, at, usageTotals{Compactions: 1})
	}
	message := &record.Message.value
	s.Model = orKeep(message.Model, s.Model)
	if message.Role == "assistant" && message.Usage.set {
		used := message.Usage.value.tokens("pi")
		s.usage("response:"+id, at, used, costOf(message.Usage.value.Cost.value.Total), true)
		s.observeContext(looseNumber{used.Input, true})
	}
	if message.Role == "user" {
		s.event("turn:"+id, at, usageTotals{Turns: 1})
	}
	for _, block := range message.Content.blocks {
		if block.Type == "toolCall" {
			s.event("tool:"+orText(string(block.ID)), at, usageTotals{ToolCalls: 1})
		}
	}
	if message.Role == "toolResult" && bool(message.IsError) {
		s.event("error:"+id, at, usageTotals{Errors: 1})
	}
}

func orKeep(value looseText, current string) string {
	if value == "" {
		return current
	}
	return string(value)
}

func costOf(number looseNumber) *float64 {
	if !number.set {
		return nil
	}
	return &number.value
}
