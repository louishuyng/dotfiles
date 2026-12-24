package agenthub

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ago is an ISO time in the past, fixed for both programs and older than what counts as now.
func (w *world) ago(days int) string {
	day := w.start.UTC().Truncate(24 * time.Hour)
	return day.AddDate(0, 0, -days).Add(-3 * time.Hour).Format("2006-01-02T15:04:05.000Z")
}

func (w *world) report(query string) reply {
	w.t.Helper()
	return w.get("/api/usage?" + query)
}

// reindex restarts the server, because a running one refreshes its index every 20 seconds.
func (w *world) reindex(query string) {
	w.t.Helper()
	w.stop()
	w.serve()
	w.report(query)
}

const (
	codexLog  = ".codex/sessions/2026/s.jsonl"
	claudeLog = ".claude/projects/project/s.jsonl"
	piLog     = ".pi/agent/sessions/s.jsonl"
)

func response(at, id string, usage string) string {
	return fmt.Sprintf(`{"timestamp":%q,"type":"token_usage_record","payload":{"response_id":%q,"usage":{%s}}}`, at, id, usage) + "\n"
}

func TestUsageOfCodexSessions(t *testing.T) {
	compare(t, func(w *world) {
		day := w.ago(1)
		meta := func(id, fields string) string {
			return fmt.Sprintf(`{"timestamp":%q,"type":"session_meta","payload":{"id":%q,"cwd":"/project","context_window":258400%s}}`, day, id, fields) + "\n"
		}
		turn := fmt.Sprintf(`{"timestamp":%q,"type":"turn_context","payload":{"turn_id":"t","model":"gpt"}}`, day) + "\n"
		count := func(at string, ordinal, input, output, last int) string {
			return fmt.Sprintf(`{"timestamp":%q,"ordinal":%d,"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":%d,"output_tokens":%d},"last_token_usage":{"input_tokens":%d},"model_context_window":1000}}}`, at, ordinal, input, output, last) + "\n"
		}
		w.put(codexLog, meta("cached", "")+turn+response(day, "r", `"input_tokens":100,"cached_input_tokens":40,"output_tokens":20,"reasoning_output_tokens":5`))
		w.put(".codex/sessions/cumulative.jsonl", meta("cumulative", "")+count(day, 1, 100, 20, 50)+count(day, 2, 150, 25, 10)+count(day, 3, 20, 5, 20))
		w.put(".codex/sessions/replaced.jsonl", meta("replaced", "")+count(day, 1, 100, 20, 0)+response(day, "x", `"input_tokens":100,"output_tokens":20`)+response(day, "x", `"input_tokens":100,"output_tokens":20`))
		w.put(".codex/sessions/both.jsonl", meta("both", "")+count(w.ago(2), 1, 100, 20, 100)+response(day, "new", `"input_tokens":50,"output_tokens":10`)+count(day, 3, 150, 30, 50))
		w.put(".codex/sessions/fork.jsonl", meta("fork", "")+response(day, "x", `"input_tokens":100,"output_tokens":20`)+response(day, "own", `"input_tokens":1`))
		w.put(".codex/sessions/imported.jsonl", meta("imported", `,"originator":"Claude import"`)+response(day, "i", `"input_tokens":999`))
		w.put(".codex/sessions/child.jsonl", meta("child", `,"source":{"subagent":{"a":1}}`)+response(day, "c", `"input_tokens":7`))
		w.put(".codex/sessions/thread.jsonl", meta("thread", `,"thread_source":"subagent"`)+response(day, "d", `"input_tokens":8`))
		w.put(".codex/sessions/copy.jsonl", meta("cached", "")+response(day, "copied", `"input_tokens":5`))
		events := ""
		for _, kind := range []string{`"type":"response_item","payload":{"type":"function_call","call_id":"c1"}`, `"type":"response_item","payload":{"type":"custom_tool_call"},"ordinal":7`, `"type":"response_item","payload":{"type":"message"}`, `"type":"compacted"`, `"type":"event_msg","payload":{"type":"context_compacted"}`, `"type":"event_msg","payload":{"type":"error"}`, `"type":"event_msg","payload":{"type":"token_count","info":null}`} {
			events += fmt.Sprintf(`{"timestamp":%q,%s}`, day, kind) + "\n"
		}
		w.put(".codex/sessions/events.jsonl", meta("events", "")+events)
		w.serve()
		w.report("")
		w.report("days=7&agent=codex")
		w.report("days=7&agent=all&project=all&model=gpt")
		w.report("days=7&model=Unknown&project=/project")
		w.report("days=7&project=none")
		w.report("days=1")
	})
}

func TestUsageOfClaudeAndPiSessions(t *testing.T) {
	compare(t, func(w *world) {
		day := w.ago(1)
		lines := func(records ...string) string {
			text := ""
			for _, record := range records {
				text += fmt.Sprintf(`{"timestamp":%q,%s}`, day, record) + "\n"
			}
			return text
		}
		w.put(claudeLog, lines(
			`"type":"user","uuid":"u1","sessionId":"parent","cwd":"/a","message":{"content":"hello"}`,
			`"type":"assistant","message":{"id":"same","model":"sonnet","usage":{"input_tokens":80,"output_tokens":5,"cache_read_input_tokens":40,"cache_creation_input_tokens":10},"content":[{"type":"tool_use","id":"tool1"}]}`,
			`"type":"assistant","message":{"id":"same","model":"sonnet","usage":{"input_tokens":80,"output_tokens":20},"content":[{"type":"tool_use","id":"tool1"}]}`,
			`"type":"assistant","message":{"id":"same","model":"sonnet","usage":{"input_tokens":80,"output_tokens":10}}`,
			`"type":"user","uuid":"a","uuid":"b","cwd":42,"message":{"content":"hello"}`,
			`"type":"user","uuid":"c","message":{"content":[{"type":"tool_result","tool_use_id":"x","is_error":true,"content":{"deep":[1]}},null,"text"]}`,
			`"type":"user","uuid":"d","isMeta":true,"message":{"content":"meta"}`,
			`"type":"user","uuid":"e","message":{"content":[{"type":"text","text":"q"}]}`,
			`"type":"assistant","message":{"id":"m","usage":{"input_tokens":"many","output_tokens":3}}`,
			`"type":"assistant","message":{"id":"neg","usage":{"input_tokens":-5,"output_tokens":1.5}}`,
			`"type":"system","subtype":"compact_boundary","uuid":"k"`,
		)+"{\"type\":\"user\",\"timestamp\":12,\"payload\":\"text\",\"message\":null}\n{\"type\":\nnot json\n\n   \n{\"timestamp\":1760000000000,\"type\":\"user\",\"uuid\":\"ms\",\"message\":{\"content\":\"old\"}}\n"+
			"{\"type\":\"user\",\"timestamp\":\"yesterday\",\"message\":{\"content\":\"x\"}}\n{\"type\":\"user\",\"uuid\":\"bad\xff\",\"timestamp\":\""+day+"\",\"message\":{\"content\":\"\xff\"}}\n")
		for name, agent := range map[string]string{"first": `"first-agent"`, "second": `"second-agent"`, "anonymous": "null"} {
			w.put(".claude/projects/project/"+name+".jsonl", lines(`"type":"assistant","sessionId":"parent","isSidechain":true,"agentId":`+agent+`,"message":{"id":"r-`+name+`","model":"haiku","usage":{"input_tokens":20,"output_tokens":1}}`))
		}
		w.put(".claude/projects/snake/x.jsonl", lines(`"type":"assistant","session_id":"snake","message":{"id":"z","usage":{"output_tokens":1e2}}`))
		w.put(piLog, lines(
			`"type":"session","id":"pi-session","cwd":"/b"`, `"type":"model_change","modelId":"kimi"`, `"type":"compaction","id":"k"`,
			`"type":"message","id":"m1","message":{"role":"user","content":[{"type":"text"}]}`,
			`"type":"message","id":"m2","message":{"role":"assistant","model":"glm","usage":{"input":10,"output":4,"cacheRead":3,"cacheWrite":2,"reasoning":1,"cost":{"total":0.1}},"content":[{"type":"toolCall","id":"t"}]}`,
			`"type":"message","id":"m3","message":{"role":"assistant","usage":{"input":1,"output":1,"cost":{"total":0.2}}}`,
			`"type":"message","id":"m4","message":{"role":"toolResult","isError":true}`,
			`"type":"message","id":"m5","message":{"role":"toolResult","isError":"yes"}`,
		))
		w.serve()
		w.report("days=7")
		w.report("days=366&agent=claude")
		w.report("days=7&agent=pi")
		w.report("from=2025-10-01&to=2025-10-12")
	})
}

func TestUsageDatesAreLocalAndWeeksStartOnMonday(t *testing.T) {
	compare(t, func(w *world) {
		w.put(codexLog, response("2026-10-12T18:00:00Z", "a", `"input_tokens":1`)+response("2026-10-12T16:59:59.999Z", "b", `"input_tokens":2`)+response("2026-10-18T10:00:00+07:00", "c", `"input_tokens":4`)+
			response("2026-10-12 18:00:00", "d", `"input_tokens":8`)+response("2026-02-30T00:00:00Z", "e", `"input_tokens":16`)+response("2026-10-12T18:00:00.123456789Z", "f", `"input_tokens":32`)+response("2026-10-12t18:00:00z", "g", `"input_tokens":64`))
		w.serve()
		w.report("from=2026-10-12&to=2026-10-19")
		w.report("from=2026-10-13&to=2026-10-13")
		w.report("to=2026-10-14&days=3")
		for _, query := range []string{"to=not-a-date", "to=2026-02-30", "from=2026-02-30&to=2026-03-01", "from=2026-01-02&to=2026-01-01", "from=2025-01-01&to=2026-01-02", "from=2025-01-01&to=2026-01-01", "to=2026-1-2", "days=0&to=2026-10-14", "days=-4&to=2026-10-14", "days=2.9&to=2026-10-14", "days=x&to=2026-10-14", "days=1e1&to=2026-10-14", "to=2026-10-14&to=2026-10-15&days=1", "days=NaN&to=2026-10-14", "days=3;to=2026-10-14&days=2", "to=2026%2D10-14&days=2", "to=2026-10-14+&days=1"} {
			w.report(query)
		}
	})
}

func TestUsageWaitsForCompleteLinesAndSurvivesTruncation(t *testing.T) {
	compare(t, func(w *world) {
		first := response(w.ago(1), "r", `"input_tokens":100,"output_tokens":20`)
		w.put(codexLog, first[:20])
		w.serve()
		w.report("days=7")
		for _, content := range []string{first, first + first, first + first + response(w.ago(1), "s", `"input_tokens":1`) + first[:30], response(w.ago(1), "new", `"input_tokens":1,"output_tokens":1`)} {
			w.put(codexLog, content)
			w.reindex("days=7")
		}
		w.remove(codexLog)
		w.reindex("days=7")
	})
}

func (w *world) sqlite(file, statements string) {
	w.t.Helper()
	w.must(exec.Command("/bin/mkdir", "-p", filepath.Dir(file)).Run())
	command := exec.Command("/usr/bin/sqlite3", file)
	command.Stdin = strings.NewReader(statements)
	if output, err := command.CombinedOutput(); err != nil {
		w.t.Fatalf("sqlite3: %v %s", err, output)
	}
}

func TestAnOldUsageCacheIsRebuilt(t *testing.T) {
	compare(t, func(w *world) {
		w.put(codexLog, response(w.ago(1), "r", `"input_tokens":100`))
		cache := filepath.Join(w.data, "cache/usage.sqlite")
		w.sqlite(cache, `CREATE TABLE files (path TEXT PRIMARY KEY, size INTEGER, mtime REAL, offset INTEGER, data TEXT);
			CREATE TABLE keep (value TEXT); INSERT INTO keep VALUES ('preserve');
			INSERT INTO files VALUES ('`+w.path(codexLog)+`', 104, 1790841600000, 104, '{"agent":"codex","id":"stale","items":{},"events":{}}');
			PRAGMA user_version = 1;`)
		w.serve()
		w.report("days=7")
		w.stop()
		output, err := exec.Command("/usr/bin/sqlite3", cache, "SELECT value FROM keep").CombinedOutput()
		w.must(err)
		w.record("kept: %s", output)
	})
}

func TestUsageOfOpenCodeSessions(t *testing.T) {
	compare(t, func(w *world) {
		w.differs("the database lacks a table", "SQL logic error: no such table: session_message (1)", "a table or column is missing")
		day, err := time.Parse(time.RFC3339, w.ago(1))
		w.must(err)
		now := day.UnixMilli()
		database := w.path(".local/share/opencode/opencode.db")
		w.sqlite(database, fmt.Sprintf(`PRAGMA journal_mode = wal;
			CREATE TABLE session_v2 (id TEXT, directory TEXT, parent_id TEXT, agent TEXT, model TEXT, time_created INTEGER, time_updated INTEGER);
			CREATE TABLE session_message (id TEXT, session_id TEXT, type TEXT, time_created INTEGER, data TEXT);
			INSERT INTO session_v2 VALUES ('s','/project',NULL,'build','{"id":"stored-model","providerID":"provider"}',%[1]d,%[1]d+1);
			INSERT INTO session_v2 VALUES ('stored-only','/project',NULL,'build','{"id":"stored-model","modelID":"wins"}',%[1]d,%[1]d+1);
			INSERT INTO session_v2 VALUES ('plain',NULL,'s','build','plain-model',%[1]d,%[1]d+2);
			INSERT INTO session_v2 VALUES ('null',NULL,'','build',NULL,%[1]d,%[1]d+3);
			INSERT INTO session_message VALUES ('low','s','assistant',%[1]d+1,'{"model":{"id":"message-model"},"tokens":{"input":20,"output":2}}');
			INSERT INTO session_message VALUES ('high','s','assistant',%[1]d,'{"model":{"id":"message-model"},"tokens":{"input":90,"output":10,"cache":{"read":10}},"cost":0.1}');
			INSERT INTO session_message VALUES ('ask','s','user',%[1]d,'{}');
			INSERT INTO session_message VALUES ('squeeze','s','compaction',%[1]d,'{}');
			INSERT INTO session_message VALUES ('tools','s','assistant',%[1]d+2,'{"content":[{"type":"tool","callID":"c","state":{"status":"error"}},{"type":"tool-call"},{"type":"text"}]}');
			INSERT INTO session_message VALUES ('broken','s','assistant',%[1]d+3,'{');
			INSERT INTO session_message VALUES ('orphan','gone','assistant',%[1]d,'{"tokens":{"input":999}}');`, now))
		w.serve()
		w.report("days=7&agent=opencode")
		w.report("days=7&model=message-model")
		w.stop()
		w.sqlite(database, "DROP TABLE session_message;")
		w.serve()
		w.report("days=7&agent=opencode")
		w.remove(database)
		w.remove(database + "-wal")
		w.remove(database + "-shm")
		w.put(database, strings.Repeat("not a database ", 100))
		if status := w.quietly(func() reply { return w.report("days=7") }).status; status != 200 {
			w.record("a broken database answered %d", status)
		}
		w.remove(database)
	})
}

func TestOversizedHistoriesWarnUntilRepaired(t *testing.T) {
	compare(t, func(w *world) {
		w.put(piLog, strings.Repeat("x", 17<<20))
		w.put(".pi/agent/sessions/long.jsonl", `{"type":"session","id":"long","timestamp":"`+w.ago(1)+`","pad":"`+strings.Repeat("y", 15<<20)+`"}`+"\n")
		w.serve()
		w.report("days=7&agent=pi")
		w.reindex("days=7&agent=pi")
		w.put(piLog, `{"type":"session","id":"repaired","timestamp":"`+w.ago(1)+`"}`+"\n")
		w.reindex("days=7&agent=pi")
	})
}

func TestUsageFindsOnlyHistoryFiles(t *testing.T) {
	compare(t, func(w *world) {
		record := response(w.ago(1), "r", `"input_tokens":1`)
		deep := strings.Repeat("d/", 12)
		w.put(".codex/sessions/"+deep+"in.jsonl", strings.Replace(record, `"r"`, `"in"`, 1))
		w.put(".codex/sessions/"+deep+"d/out.jsonl", strings.Replace(record, `"r"`, `"out"`, 1))
		w.put(".codex/sessions/note.txt", record)
		w.put("outside.jsonl", record)
		w.link("outside.jsonl", ".codex/sessions/link.jsonl")
		w.put(".codex/sessions/denied.jsonl", record)
		w.chmod(".codex/sessions/denied.jsonl", 0)
		w.mkdir(".claude/projects/closed")
		w.chmod(".claude/projects/closed", 0)
		w.serve()
		w.report("days=7")
		w.chmod(".claude/projects/closed", 0o755)
	})
}
