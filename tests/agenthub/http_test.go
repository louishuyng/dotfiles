package agenthub

import (
	"net/http"
	"strings"
	"testing"
)

const newSkill = `{"name":"new-skill","description":"Useful","content":"Do this."}`

func TestReadsNeedALocalHost(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		for _, host := range []string{
			"agent-hub.localhost:1355", "agent-hub.localhost", "localhost:1", "127.0.0.1", "[::1]:80", "LOCALHOST",
			"evil.example", "agent-hub.localhost.evil.example", "evil.example:4310", "127.0.0.1.evil.example",
			"0.0.0.0", "127.1", "localhost.", "%6cocalhost",
		} {
			w.record("host %s", host)
			w.send(attempt{method: http.MethodGet, path: "/api/health", host: host})
		}
		for _, host := range []string{"localhost@evil.example", "user@localhost", "[::1", "localhost:port"} {
			w.refusedEarly(attempt{method: http.MethodGet, path: "/api/health", host: host})
		}
	})
}

func TestWritesNeedALocalOriginAndToken(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		valid := w.signed("/api/skills/create", newSkill)
		for _, change := range []func(*attempt){
			func(a *attempt) { a.token = "" },
			func(a *attempt) { a.token = strings.ToUpper(a.token) },
			func(a *attempt) { a.token = a.token[:63] },
			func(a *attempt) { a.token += "0" },
			func(a *attempt) { a.origin = "" },
			func(a *attempt) { a.origin = "null" },
			func(a *attempt) { a.origin = "https://evil.example" },
			func(a *attempt) { a.origin = "http://localhost" },
			func(a *attempt) { a.origin = "file://" + a.host },
			func(a *attempt) { a.origin = a.host },
			func(a *attempt) { a.host, a.origin = "evil.example", "http://evil.example" },
			func(a *attempt) { a.host = "localhost:9" },
			func(a *attempt) { a.token, a.path = "", "/api/unknown" },
		} {
			refused := valid
			change(&refused)
			w.record("host %s origin %s token length %d", strings.ReplaceAll(refused.host, w.address(), "<address>"), strings.ReplaceAll(refused.origin, w.address(), "<address>"), len(refused.token))
			w.send(refused)
		}
		w.tree("after the refusals")
		valid.host, valid.origin = "agent-hub.localhost:1355", "https://agent-hub.localhost:1355"
		w.send(valid)
	})
}

func TestUnknownRoutesAndMethods(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		for _, path := range []string{"/api/unknown", "/api/", "/api/state/", "/api/skills/create", "/api/document", "/api/document?id=", "/api/health?x=1"} {
			w.get(path)
		}
		w.refusedEarly(attempt{method: http.MethodGet, path: "/api/document?id=%zz", host: "localhost"})
		for _, method := range []string{http.MethodPut, http.MethodDelete, http.MethodHead, http.MethodOptions, http.MethodPatch} {
			for _, path := range []string{"/api/health", "/", "/missing.js"} {
				w.send(attempt{method: method, path: path, host: "localhost"})
			}
		}
		for _, path := range []string{"/api/unknown", "/api/", "/api/health", "/api/skills/create/", "/index.html"} {
			w.postText(path, "{}")
		}
	})
}

func TestBodiesAreChecked(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		for _, body := range []string{"[]", "", "null", "1", `"text"`, "{", `{"path":}`, `{"path":"/x",}`, "{} {}", `{"path":"a","path":"/tmp"}`, `{"path":3}`, `{"path":null}`, "{\"path\":\"\t\"}", `{"path":"\ud800"}`, `{"path":"\u00e9\ud83d\ude00"}`, strings.Repeat("[", 2000)} {
			w.postText("/api/project/select", body)
		}
		for _, kind := range []string{"", "text/plain", "application/json; charset=utf-8", "application/jsonp", "Application/JSON"} {
			w.record("type %s", kind)
			a := w.signed("/api/project/select", `{"path":"relative"}`)
			a.kind = kind
			w.send(a)
		}
		limit := 3 << 20
		envelope := len(`{"path":"relative","pad":""}`)
		for _, size := range []int{limit - 1, limit, limit + 1} {
			w.postText("/api/project/select", `{"path":"relative","pad":"`+strings.Repeat("x", size-envelope)+`"}`)
		}
	})
}

func TestInventoryAndSkillCreation(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.state()
		w.postText("/api/skills/create", newSkill)
		w.state()
		for _, body := range []string{
			newSkill,
			`{"name":"../outside","description":"bad","content":"bad"}`,
			`{"name":"UPPER","description":"bad","content":"bad"}`,
			`{"name":"","description":"bad","content":"bad"}`,
			`{"name":"no-description","description":"","content":"text"}`,
			`{"name":"quotes","description":"It's \"quoted\": yes # no\nnext","content":"---\nmore"}`,
			`{"name":"no-content","description":"d","content":""}`,
			`{"name":"wide","description":"Tiếng Việt 😀","content":"Nội dung"}`,
		} {
			w.postText("/api/skills/create", body)
		}
		w.get("/api/vendors")
		w.get("/api/health")
		w.state()
	})
}

func TestInvalidGlobalSourceKeepsThePage(t *testing.T) {
	compare(t, func(w *world) {
		w.put(w.ai("hooks/claude.json"), "broken JSON")
		w.serve()
		w.state()
		w.document("hooks:claude")
		w.get("/api/shared")
	})
}

func TestStaticFilesStayInsideTheBuild(t *testing.T) {
	compare(t, func(w *world) {
		for name, content := range map[string]string{
			"dist/index.html": "page", "dist/assets/app.js": "script", "dist/a.css": "css", "dist/a.svg": "<svg/>", "dist/a.png": "png", "dist/a.woff2": "font",
			"dist/plain": "plain", "dist/data.json": "{}", "dist/a b.txt": "space", "dist/.hidden": "dot", "secret.txt": "secret", "outside/deep.js": "outside",
		} {
			w.put(w.ai("agent-hub/"+name), content)
		}
		w.link(w.ai("agent-hub/secret.txt"), w.ai("agent-hub/dist/link.txt"))
		w.link(w.ai("agent-hub/secret.txt"), w.ai("agent-hub/dist/link"))
		w.link(w.ai("agent-hub/outside"), w.ai("agent-hub/dist/folder"))
		w.must(symlink("assets/app.js", w.ai("agent-hub/dist/inner.js")))
		w.must(symlink("../../secret.txt", w.ai("agent-hub/dist/assets/up.txt")))
		w.must(symlink("loop", w.ai("agent-hub/dist/loop")))
		w.serve()
		for _, path := range []string{
			"/", "/index.html", "/usage", "/deep/page/route", "/assets", "/assets/", "/assets/app.js", "/assets/app.js?v=1", "/assets/./app.js", "/a.css", "/a.svg", "/a.png", "/a.woff2", "/plain", "/data.json",
			"/a%20b.txt", "/.hidden", "/missing.js", "/../secret.txt", "/assets/../../secret.txt", "/%2e%2e/secret.txt", "/link.txt", "/link", "/folder/deep.js",
			"/inner.js", "/assets/up.txt", "/loop", "/loop.js", "/a%5c..%5csecret.txt", "/apix",
		} {
			w.get(path)
		}
		for _, path := range []string{"/..%2fsecret.txt", "/a%00.js", "/page%zz"} {
			w.refusedEarly(attempt{method: http.MethodGet, path: path, host: "localhost"})
		}
		w.send(attempt{method: http.MethodHead, path: "/assets/app.js", host: "localhost"})
	})
}

func TestAMissingBuildIsReported(t *testing.T) {
	compare(t, func(w *world) {
		w.serve()
		w.get("/")
		w.get("/usage")
		w.get("/../x")
	})
}
