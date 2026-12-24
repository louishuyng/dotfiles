package agenthub

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type server struct {
	command *exec.Cmd
	port    int
	token   string
	output  *os.File
}

var recordedHeaders = []string{"Content-Type", "Cache-Control", "X-Content-Type-Options", "Content-Security-Policy", "Referrer-Policy", "X-Frame-Options"}

// serve starts the web application on a free port and reads its token.
func (w *world) serve() {
	w.t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	w.must(err)
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	output, err := os.Create(filepath.Join(scratch, w.t.Name()+".log"))
	w.must(err)
	command := exec.Command(w.binary, "serve")
	command.Env = append(w.environment[:len(w.environment):len(w.environment)], fmt.Sprintf("PORT=%d", port))
	command.Dir = w.base
	command.Stdout = output
	command.Stderr = output
	w.must(command.Start())
	w.server = &server{command: command, port: port, output: output}
	for range 400 {
		connection, err := net.Dial("tcp", w.address())
		if err == nil {
			connection.Close()
			w.server.token = w.fetchToken()
			w.secrets = append(w.secrets, w.server.token)
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	content, _ := os.ReadFile(output.Name())
	w.t.Fatalf("%s did not listen: %s", w.binary, content)
}

func (w *world) address() string { return fmt.Sprintf("127.0.0.1:%d", w.server.port) }

func (w *world) fetchToken() string {
	w.t.Helper()
	response, err := http.Get("http://" + w.address() + "/api/state")
	w.must(err)
	defer response.Body.Close()
	var state struct{ Token string }
	w.must(json.NewDecoder(response.Body).Decode(&state))
	return state.Token
}

// stop asks the server to finish and records how it did.
func (w *world) stop() {
	if w.server == nil {
		return
	}
	command := w.server.command
	command.Process.Signal(syscall.SIGTERM)
	finished := make(chan error, 1)
	go func() { finished <- command.Wait() }()
	select {
	case <-finished:
	case <-time.After(8 * time.Second):
		command.Process.Kill()
		<-finished
		w.record("the server had to be killed")
	}
	w.server.output.Close()
	content, _ := os.ReadFile(w.server.output.Name())
	w.record("server exit %d\n%s", command.ProcessState.ExitCode(), strings.ReplaceAll(string(content), fmt.Sprint(w.server.port), "<port>"))
	w.server = nil
}

type attempt struct {
	method, path, body string
	host, origin       string
	token, kind        string
}

type reply struct {
	status int
	body   any
}

// send makes one request and records it with the whole reply.
func (w *world) send(a attempt) reply {
	w.t.Helper()
	request := &http.Request{Method: a.method, URL: &url.URL{Scheme: "http", Host: w.address(), Opaque: a.path}, Header: http.Header{}, Host: a.host}
	if a.method == http.MethodPost {
		request.Body = io.NopCloser(strings.NewReader(a.body))
		request.ContentLength = int64(len(a.body))
	}
	for name, value := range map[string]string{"Origin": a.origin, "X-Agent-Hub-Token": a.token, "Content-Type": a.kind} {
		if value != "" {
			request.Header.Set(name, value)
		}
	}
	response, err := (&http.Client{Timeout: 60 * time.Second}).Do(request)
	if err != nil {
		w.t.Fatalf("%s %s %s: %v", filepath.Base(w.binary), a.method, a.path, err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	w.must(err)
	w.record("%s %s", a.method, a.path)
	if a.body != "" {
		w.record("body: %.2000s", a.body)
	}
	w.record("status %d", response.StatusCode)
	for _, name := range recordedHeaders {
		w.record("%s: %s", name, response.Header.Get(name))
	}
	result := reply{status: response.StatusCode}
	if json.Unmarshal(content, &result.body) != nil {
		w.record("%s", content)
		return result
	}
	w.record("%s", pretty(content))
	return result
}

// pretty keeps the member order of the reply.
func pretty(content []byte) string {
	var out strings.Builder
	raw := json.RawMessage(content)
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	encoder.Encode(raw)
	return out.String()
}

func (w *world) get(path string) reply {
	w.t.Helper()
	return w.send(attempt{method: http.MethodGet, path: path, host: w.address()})
}

func (w *world) post(path string, body any) reply {
	w.t.Helper()
	return w.postText(path, encode(body))
}

func (w *world) postText(path, body string) reply {
	w.t.Helper()
	return w.send(w.signed(path, body))
}

func (w *world) signed(path, body string) attempt {
	return attempt{method: http.MethodPost, path: path, body: body, host: w.address(), origin: "http://" + w.address(), token: w.server.token, kind: "application/json"}
}

func encode(value any) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		panic(err)
	}
	return strings.TrimSpace(out.String())
}

type object = map[string]any

// at walks a reply by member names and list positions.
func (r reply) at(path ...any) any {
	value := r.body
	for _, step := range path {
		switch step := step.(type) {
		case string:
			members, _ := value.(object)
			value = members[step]
		case int:
			items, _ := value.([]any)
			if step >= len(items) {
				return nil
			}
			value = items[step]
		}
	}
	return value
}

func (r reply) text(path ...any) string {
	text, _ := r.at(path...).(string)
	return text
}

// find returns the first item of a list whose member has this value.
func (r reply) find(list, member string, value any) reply {
	items, _ := r.at(list).([]any)
	for _, item := range items {
		if found, ok := item.(object); ok && found[member] == value {
			return reply{r.status, found}
		}
	}
	return reply{r.status, object{}}
}

// state reads the inventory.
func (w *world) state() reply {
	w.t.Helper()
	return w.get("/api/state")
}

func (w *world) document(id string) reply {
	w.t.Helper()
	return w.get("/api/document?id=" + url.QueryEscape(id))
}

// save edits a document from its current revision.
func (w *world) save(id, content string) reply {
	w.t.Helper()
	return w.post("/api/document/save", object{"id": id, "content": content, "revision": w.document(id).text("revision")})
}

func (w *world) sync() reply {
	w.t.Helper()
	plan := w.post("/api/sync/preview", object{})
	return w.post("/api/sync/apply", object{"revision": plan.text("revision")})
}

// share saves a shared setup from its current revision.
func (w *world) share(setup string) reply {
	w.t.Helper()
	revision := w.get("/api/shared").text("revision")
	return w.postText("/api/shared/save", `{"value":`+setup+`,"revision":"`+revision+`"}`)
}
