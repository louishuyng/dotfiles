package hub

import (
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/url"
	"path/filepath"
	"strconv"
	"time"
)

// modelName reads OpenCode's model field: a name, or an object, stored as JSON or as is.
type modelName string

func (m *modelName) UnmarshalJSONFrom(in *jsontext.Decoder) error {
	switch in.PeekKind() {
	case '"':
		return (*looseText)(m).UnmarshalJSONFrom(in)
	case '{':
		var model struct {
			ModelID looseText `json:"modelID"`
			ID      looseText `json:"id"`
		}
		if err := json.UnmarshalDecode(in, &model); err != nil {
			return err
		}
		*m = modelName(orKeep(model.ModelID, string(model.ID)))
		return nil
	}
	return in.SkipValue()
}

func parseModel(stored string) string {
	var name modelName
	if json.Unmarshal([]byte(stored), &name, lenient) != nil {
		return stored
	}
	return string(name)
}

type openCodeMessage struct {
	Model   modelName           `json:"model"`
	Tokens  present[tokenUsage] `json:"tokens"`
	Cost    looseNumber         `json:"cost"`
	Content messageContent      `json:"content"`
}

// openCodeSessions reads OpenCode's own database, which is never written.
func (u *Usage) openCodeSessions() ([]*session, error) {
	file := filepath.Join(u.home, ".local/share/opencode/opencode.db")
	if !exists(file) {
		return nil, nil
	}
	address := url.URL{Scheme: "file", Path: file, RawQuery: "mode=ro&_pragma=busy_timeout(1500)"}
	db, err := sql.Open("sqlite", address.String())
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT id, directory, parent_id, model, time_created, time_updated FROM session_v2")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sessions []*session
	byID := map[string]*session{}
	for rows.Next() {
		var id string
		var directory, parent, model sql.NullString
		var created, updated int64
		if err := rows.Scan(&id, &directory, &parent, &model, &created, &updated); err != nil {
			return nil, err
		}
		s := newSession("opencode", id)
		s.Project = directory.String
		s.Subagent = parent.String != ""
		s.StartedAt = isoTime(time.UnixMilli(created))
		s.UpdatedAt = isoTime(time.UnixMilli(updated))
		s.Model = orKeep(looseText(parseModel(model.String)), s.Model)
		sessions = append(sessions, s)
		byID[id] = s
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return sessions, readOpenCodeMessages(db, byID)
}

func readOpenCodeMessages(db *sql.DB, sessions map[string]*session) error {
	rows, err := db.Query("SELECT id, session_id, type, time_created, data FROM session_message ORDER BY time_created")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, sessionID, kind string
		var created int64
		var data sql.RawBytes
		if err := rows.Scan(&id, &sessionID, &kind, &created, &data); err != nil {
			return err
		}
		s := sessions[sessionID]
		if s == nil {
			continue
		}
		var message openCodeMessage
		if json.Unmarshal(data, &message, lenient) != nil {
			s.Errors++
			continue
		}
		s.consumeOpenCode(id, kind, isoTime(time.UnixMilli(created)), &message)
	}
	return rows.Err()
}

func (s *session) consumeOpenCode(id, kind, at string, message *openCodeMessage) {
	s.Model = orKeep(looseText(message.Model), s.Model)
	switch kind {
	case "assistant":
		if message.Tokens.set {
			used := message.Tokens.value.tokens("opencode")
			s.usage("response:"+id, at, used, costOf(message.Cost), true)
			s.observeContext(looseNumber{used.Input, true})
		}
	case "user":
		s.event("turn:"+id, at, usageTotals{Turns: 1})
	case "compaction":
		s.event("compact:"+id, at, usageTotals{Compactions: 1})
	}
	for i, block := range message.Content.blocks {
		if block.Type != "tool" && block.Type != "tool-call" {
			continue
		}
		call := usageTotals{ToolCalls: 1}
		if block.State.value.Status == "error" {
			call.Errors = 1
		}
		s.event("tool:"+orText(string(block.CallID), string(block.ID), id+":"+strconv.Itoa(i)), at, call)
	}
}
