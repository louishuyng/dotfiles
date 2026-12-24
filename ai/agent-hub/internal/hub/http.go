package hub

import (
	"crypto/subtle"
	"encoding/json/v2"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"

	"dotfiles/agent-hub/internal/jsondoc"
)

const (
	maxBody       = 3 << 20
	contentPolicy = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"
)

var (
	errEnablement = errors.New("Enablement must be true or false.")
	contentTypes  = map[string]string{
		".html":  "text/html; charset=utf-8",
		".js":    "application/javascript",
		".css":   "text/css",
		".svg":   "image/svg+xml",
		".png":   "image/png",
		".woff2": "font/woff2",
	}
)

// allowedHost blocks DNS rebinding: a foreign name that resolves to this Mac.
func allowedHost(host string) bool {
	address, err := url.Parse("http://" + host)
	return err == nil && slices.Contains([]string{"agent-hub.localhost", "127.0.0.1", "localhost", "::1"}, address.Hostname())
}

func (s *Server) authorized(r *http.Request) bool {
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin.Scheme != "http" && origin.Scheme != "https" || origin.Host != r.Host || !allowedHost(r.Host) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Agent-Hub-Token")), []byte(s.token)) == 1
}

type failure struct {
	Error string `json:"error"`
}

func reply(w http.ResponseWriter, status int, value any) {
	content, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		status = http.StatusInternalServerError
		content = []byte(`{"error":"The operation failed. Check Agent Hub logs."}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(content)
}

func respond(w http.ResponseWriter, value any, err error) {
	switch {
	case err == nil:
		reply(w, http.StatusOK, value)
	case isMissing(err):
		reply(w, http.StatusNotFound, failure{err.Error()})
	default:
		reply(w, http.StatusBadRequest, failure{err.Error()})
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", contentPolicy)
	header.Set("Referrer-Policy", "no-referrer")
	header.Set("X-Frame-Options", "DENY")
	if !allowedHost(r.Host) {
		reply(w, http.StatusForbidden, failure{"Agent Hub accepts only local requests."})
		return
	}
	name, isAPI := strings.CutPrefix(r.URL.Path, "/api/")
	switch {
	case isAPI && r.Method == http.MethodGet:
		s.read(w, r, name)
	case isAPI && r.Method == http.MethodPost:
		s.act(w, r, name)
	case isAPI:
		reply(w, http.StatusNotFound, failure{"Unknown endpoint."})
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		s.serveFile(w, r)
	default:
		reply(w, http.StatusMethodNotAllowed, failure{"Method not supported."})
	}
}

type stateReply struct {
	State
	Token   string        `json:"token"`
	Service ServiceStatus `json:"service"`
}

func (s *Server) read(w http.ResponseWriter, r *http.Request, name string) {
	var value any
	var err error
	switch name {
	case "state":
		value, err = s.state()
	case "usage":
		value, err = s.usage.Report(r.URL.Query())
	case "document":
		s.config.Lock()
		value, err = s.settings.ReadDocument(r.URL.Query().Get("id"))
		s.config.Unlock()
	case "shared":
		s.config.Lock()
		value, err = s.shared.Snapshot()
		s.config.Unlock()
	case "vendors":
		var vendors []Vendor
		vendors, err = s.vendors.List()
		value = map[string]any{"vendors": vendors}
	case "health":
		value = map[string]any{"ok": true, "service": s.service.status()}
	default:
		reply(w, http.StatusNotFound, failure{"Unknown endpoint."})
		return
	}
	respond(w, value, err)
}

func (s *Server) state() (stateReply, error) {
	s.config.Lock()
	state, err := s.settings.Inventory()
	s.config.Unlock()
	if err != nil {
		return stateReply{}, err
	}
	s.mu.Lock()
	if s.maintenance != "" {
		state.Warnings = append(state.Warnings, s.maintenance)
	}
	if s.startup != "" {
		state.Warnings = append(state.Warnings, "Global configuration: "+s.startup)
	}
	s.mu.Unlock()
	return stateReply{state, s.token, s.service.status()}, nil
}

func (s *Server) act(w http.ResponseWriter, r *http.Request, name string) {
	if !s.authorized(r) {
		reply(w, http.StatusForbidden, failure{"This request needs a same-origin Agent Hub session. Refresh the page."})
		return
	}
	run := s.actions[name]
	if run == nil {
		reply(w, http.StatusNotFound, failure{"Unknown action."})
		return
	}
	body, err := readBody(w, r)
	if err != nil {
		respond(w, nil, err)
		return
	}
	value, err := run(body)
	respond(w, value, err)
}

func readBody(w http.ResponseWriter, r *http.Request) (*jsondoc.Object, error) {
	content, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		return nil, errors.New("Request exceeds the 3 MB limit.")
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return nil, errors.New("Send JSON configuration data.")
	}
	value, err := jsondoc.Parse(string(content))
	if err != nil {
		return nil, errors.New("Request contains invalid JSON.")
	}
	body, ok := value.(*jsondoc.Object)
	if !ok {
		return nil, errors.New("Expected a JSON object.")
	}
	return body, nil
}

// serveFile serves the built page. Unknown paths without an extension are page routes.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	if !fs.ValidPath(name) {
		reply(w, http.StatusForbidden, failure{"Invalid path."})
		return
	}
	root, err := os.OpenRoot(s.dist)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer root.Close()
	info, err := root.Stat(name)
	if err != nil && path.Ext(name) != "" {
		reply(w, http.StatusNotFound, failure{"File not found."})
		return
	}
	if err != nil || info.IsDir() {
		name = "index.html"
	}
	content, err := root.ReadFile(name)
	if err != nil {
		respond(w, nil, err)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "application/octet-stream")
	if kind := contentTypes[path.Ext(name)]; kind != "" {
		header.Set("Content-Type", kind)
	}
	header.Set("Cache-Control", "public, max-age=3600")
	if name == "index.html" {
		header.Set("Cache-Control", "no-cache")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		w.Write(content)
	}
}
