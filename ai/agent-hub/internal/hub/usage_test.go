package hub

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const stamp = "2026-10-13T00:00:00Z"

func feed(t *testing.T, agent string, records ...string) *session {
	t.Helper()
	s := newSession(agent, "s")
	for _, record := range records {
		ok(t, s.consume([]byte(record)))
	}
	return s
}

func (s *session) total() usageTotals {
	var total usageTotals
	for _, event := range s.counted() {
		total.add(&event.usageTotals)
	}
	return total
}

func (u *Usage) report(t *testing.T, query string) UsageReport {
	t.Helper()
	return must[UsageReport](t)(u.Report(must[url.Values](t)(url.ParseQuery(query))))
}

func (u *Usage) count(t *testing.T, table string) (rows int) {
	t.Helper()
	ok(t, u.db.QueryRow("SELECT COUNT(*) FROM "+table).Scan(&rows))
	return rows
}

func newUsage(t *testing.T) *Usage {
	home := t.TempDir()
	usage := NewUsage(home, filepath.Join(home, "cache"))
	t.Cleanup(usage.Close)
	return usage
}

func TestCacheIsCountedOnce(t *testing.T) {
	codex := feed(t, "codex", `{"timestamp":"`+stamp+`","type":"token_usage_record","payload":{"response_id":"r","usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":20,"reasoning_output_tokens":5}}}`)
	check(t, codex.total().usageTokens == usageTokens{Input: 100, CacheRead: 40, Output: 20, Reasoning: 5}, "%+v", codex.total())
	claude := feed(t, "claude", `{"timestamp":"`+stamp+`","type":"assistant","message":{"id":"r","usage":{"input_tokens":60,"cache_read_input_tokens":40,"cache_creation_input_tokens":10}}}`)
	check(t, claude.total().Input == 110, "%+v", claude.total())
}

func TestCodexResponsesReplaceCumulativeCounters(t *testing.T) {
	response := `{"timestamp":"` + stamp + `","type":"token_usage_record","payload":{"response_id":"r","usage":{"input_tokens":100,"output_tokens":20}}}`
	s := feed(t, "codex", `{"timestamp":"`+stamp+`","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":100,"output_tokens":20}}}}`, response, response)
	check(t, s.total().Input+s.total().Output == 120, "%+v", s.total())
}

func TestCodexKeepsUsageFromBeforeResponsesWereRecorded(t *testing.T) {
	s := feed(t, "codex",
		`{"timestamp":"2026-10-12T00:00:00Z","ordinal":1,"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":100,"output_tokens":20},"last_token_usage":{"input_tokens":100}}}}`,
		`{"timestamp":"2026-10-13T00:00:00Z","ordinal":2,"type":"token_usage_record","payload":{"response_id":"new","usage":{"input_tokens":50,"output_tokens":10}}}`,
		`{"timestamp":"2026-10-13T00:00:01Z","ordinal":3,"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":150,"output_tokens":30},"last_token_usage":{"input_tokens":50}}}}`)
	check(t, s.total().Input+s.total().Output == 180, "%+v", s.total())
	check(t, *s.Context == 50 && *s.PeakContext == 100, "context %v peak %v", *s.Context, *s.PeakContext)
}

func TestClaudeStreamingCountsOnce(t *testing.T) {
	var records []string
	for _, output := range []int{5, 20, 10} {
		records = append(records, fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"id":"same","model":"sonnet","usage":{"input_tokens":80,"output_tokens":%d},"content":[{"type":"tool_use","id":"tool1"}]}}`, stamp, output))
	}
	total := feed(t, "claude", records...).total()
	check(t, total.Output == 20 && total.ToolCalls == 1, "%+v", total)
}

func TestRecordsWithUnexpectedShapesStillCount(t *testing.T) {
	s := feed(t, "claude",
		`{"type":"user","timestamp":"`+stamp+`","uuid":"a","uuid":"b","cwd":42,"message":{"content":"hello"}}`,
		`{"type":"user","timestamp":"`+stamp+`","uuid":"c","message":{"content":[{"type":"tool_result","tool_use_id":"x","is_error":true,"content":{"deep":[1]}},null,"text"]}}`,
		`{"type":"assistant","timestamp":"`+stamp+`","message":{"id":"m","usage":{"input_tokens":"many","output_tokens":3}}}`,
		`{"type":"user","timestamp":12,"payload":"text","message":null}`)
	total := s.total()
	check(t, total.Turns == 1 && total.Errors == 1 && total.Output == 3, "%+v", total)
	check(t, newSession("claude", "s").consume([]byte(`{"type":`)) != nil, "accepted a cut record")
}

func TestDatesAreLocalAndWeeksStartOnMonday(t *testing.T) {
	zone := must[*time.Location](t)(time.LoadLocation("Asia/Ho_Chi_Minh"))
	same(t, localDate("2026-10-12T18:00:00Z", zone), "2026-10-13")
	same(t, weekOf("2026-10-18"), "2026-10-12")
	same(t, weekOf("2026-10-12"), "2026-10-12")
}

func TestIndexWaitsForCompleteLinesAndSurvivesTruncation(t *testing.T) {
	usage := newUsage(t)
	file := filepath.Join(usage.home, ".codex/sessions/s.jsonl")
	record := func(id string, input, output int) string {
		return fmt.Sprintf(`{"timestamp":%q,"type":"token_usage_record","payload":{"response_id":%q,"usage":{"input_tokens":%d,"output_tokens":%d}}}`, isoTime(time.Now()), id, input, output)
	}
	first := record("r", 100, 20)
	expect := func(content string, tokens float64) {
		t.Helper()
		put(t, file, content)
		usage.refreshedAt = time.Time{}
		report := usage.report(t, "days=7")
		check(t, report.Summary.Tokens == tokens, "tokens %v, want %v", report.Summary.Tokens, tokens)
		check(t, len(report.Daily) == 7, "%d days", len(report.Daily))
	}
	expect(first[:20], 0)
	expect(first+"\n", 120)
	expect(first+"\n"+first+"\n", 120)
	expect(record("new", 1, 1)+"\n", 2)
	ok(t, os.Remove(file))
	usage.refreshedAt = time.Time{}
	usage.report(t, "days=7")
	check(t, usage.count(t, "files") == 0, "a deleted history stayed in the cache")
}

func TestSidechainsAreDistinctAfterAnOldCacheIsRebuilt(t *testing.T) {
	usage := newUsage(t)
	source := filepath.Join(usage.home, ".claude/projects/project")
	for _, s := range []struct {
		name, agent string
		input       int
	}{{"parent", "null", 100}, {"first", `"first-agent"`, 20}, {"second", `"second-agent"`, 30}} {
		put(t, filepath.Join(source, s.name+".jsonl"), fmt.Sprintf(`{"type":"assistant","timestamp":%q,"sessionId":"parent-session","isSidechain":%t,"agentId":%s,"message":{"id":"response-%s","model":"sonnet","usage":{"input_tokens":%d,"output_tokens":1}}}`+"\n", isoTime(time.Now()), s.agent != "null", s.agent, s.name, s.input))
	}
	ok(t, os.MkdirAll(usage.cache, 0o755))
	stale := must[*sql.DB](t)(sql.Open("sqlite", filepath.Join(usage.cache, "usage.sqlite")))
	must[sql.Result](t)(stale.Exec(`CREATE TABLE files (path TEXT PRIMARY KEY, size INTEGER, mtime REAL, offset INTEGER, data TEXT);
		CREATE TABLE keep (value TEXT); INSERT INTO keep VALUES ('preserve');`))
	for _, name := range fileNames(source) {
		info := must[os.FileInfo](t)(os.Stat(filepath.Join(source, name)))
		must[sql.Result](t)(stale.Exec("INSERT INTO files VALUES (?,?,?,?,?)", filepath.Join(source, name), info.Size(), milliseconds(info), info.Size(), `{"agent":"claude","id":"parent-session","subagent":true,"items":{},"events":{}}`))
	}
	ok(t, stale.Close())
	report := usage.report(t, "days=7&agent=claude")
	check(t, report.Summary.Tokens == 153 && report.Summary.Sessions == 3, "%+v", report.Summary)
	var ids []string
	for _, row := range report.Sessions {
		ids = append(ids, row.ID)
	}
	slices.Sort(ids)
	check(t, slices.Equal(ids, []string{"parent-session", "subagent:first-agent", "subagent:second-agent"}), "%v", ids)
	check(t, usage.count(t, "keep") == 1, "unrelated table lost")
}

func TestOpenCodeModelsAndPeakContext(t *testing.T) {
	usage := newUsage(t)
	folder := filepath.Join(usage.home, ".local/share/opencode")
	ok(t, os.MkdirAll(folder, 0o755))
	db := must[*sql.DB](t)(sql.Open("sqlite", filepath.Join(folder, "opencode.db")))
	now := time.Now().UnixMilli()
	must[sql.Result](t)(db.Exec(`CREATE TABLE session_v2 (id TEXT, directory TEXT, parent_id TEXT, agent TEXT, model TEXT, time_created INTEGER, time_updated INTEGER);
		CREATE TABLE session_message (id TEXT,session_id TEXT,type TEXT,time_created INTEGER,data TEXT);`))
	for _, id := range []string{"s", "stored-only"} {
		must[sql.Result](t)(db.Exec("INSERT INTO session_v2 VALUES (?,?,?,?,?,?,?)", id, "/project", nil, "build", `{"id":"stored-model","providerID":"provider"}`, now, now+1))
	}
	must[sql.Result](t)(db.Exec("INSERT INTO session_message VALUES (?,?,?,?,?)", "low", "s", "assistant", now+1, `{"model":{"id":"message-model"},"tokens":{"input":20,"output":2}}`))
	must[sql.Result](t)(db.Exec("INSERT INTO session_message VALUES (?,?,?,?,?)", "high", "s", "assistant", now, `{"model":{"id":"message-model"},"tokens":{"input":90,"output":10,"cache":{"read":10}},"cost":0.1}`))
	ok(t, db.Close())
	sessions := must[[]*session](t)(usage.openCodeSessions())
	check(t, sessions[0].Model == "message-model" && *sessions[0].Context == 20 && *sessions[0].PeakContext == 100, "%+v", sessions[0])
	check(t, sessions[1].Model == "stored-model", "%+v", sessions[1])
	report := usage.report(t, "days=7&agent=opencode")
	check(t, report.Summary.Tokens == 132 && *report.Summary.Cost == 0.1, "%+v", report.Summary)
	check(t, slices.Contains(report.Models, "message-model") && !contains(report.Models, "{"), "%v", report.Models)
}

func TestInvalidDatesFailBeforeIndexing(t *testing.T) {
	usage := newUsage(t)
	for _, query := range []string{"to=not-a-date", "to=2026-02-30", "from=2026-02-30&to=2026-03-01", "from=2026-01-02&to=2026-01-01", "from=2025-01-01&to=2026-01-02"} {
		_, err := usage.Report(must[url.Values](t)(url.ParseQuery(query)))
		rejects(t, err, "valid date range")
	}
	check(t, usage.db == nil, "an invalid query opened the cache")
}

func TestOversizedHistoriesWarnUntilRepaired(t *testing.T) {
	usage := newUsage(t)
	file := filepath.Join(usage.home, ".pi/agent/sessions/large.jsonl")
	put(t, file, strings.Repeat("x", 17<<20))
	for range 2 {
		usage.refreshedAt = time.Time{}
		ok(t, usage.refresh())
		check(t, usage.count(t, "failures") == 1 && contains(usage.warnings, "Oversized history record"), "%v", usage.warnings)
	}
	put(t, file, `{"type":"session","id":"repaired","timestamp":"`+isoTime(time.Now())+`"}`+"\n")
	usage.refreshedAt = time.Time{}
	ok(t, usage.refresh())
	check(t, usage.count(t, "failures") == 0 && !contains(usage.warnings, "Oversized history record"), "%v", usage.warnings)
}

func TestACacheWithAnotherSchemaIsRebuilt(t *testing.T) {
	usage := newUsage(t)
	path := filepath.Join(usage.home, ".codex/sessions/a.jsonl")
	put(t, path, `{"timestamp":"`+stamp+`","type":"token_usage_record","payload":{"response_id":"r","usage":{"input_tokens":100}}}`+"\n")
	ok(t, usage.open())
	info := must[os.FileInfo](t)(os.Stat(path))
	_, err := usage.db.Exec("INSERT INTO files VALUES (?, ?, ?, ?, ?)", path, info.Size(), milliseconds(info), info.Size(), `{"contextLimit":{"window_id":"w"}}`)
	ok(t, err)
	_, err = usage.db.Exec("PRAGMA user_version = 1")
	ok(t, err)
	usage.Close()
	usage.db = nil

	report := usage.report(t, "from=2026-10-13&to=2026-10-13")

	check(t, report.Summary.Tokens == 100, "%+v", report.Summary)
}
