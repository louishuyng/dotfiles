// Prints how much of this repo each language holds, and fails on code in a language the rule in
// docs/architecture.md does not allow at that path.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var preferred = []string{"Blood", "Rust", "Go", "Lua"}

var languages = map[string]string{
	".blood": "Blood", ".rs": "Rust", ".go": "Go", ".lua": "Lua",
	".fish": "Shell", ".sh": "Shell", ".bash": "Shell", ".zsh": "Shell", ".bats": "Shell", ".nu": "Nushell",
	".js": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript", ".jsx": "JavaScript",
	".ts": "TypeScript", ".tsx": "TypeScript", ".swift": "Swift", ".py": "Python", ".rb": "Ruby",
	".el": "Emacs Lisp", ".vim": "Vim Script",
}

var interpreters = map[string]string{
	"bash": "Shell", "sh": "Shell", "zsh": "Shell", "fish": "Shell", "python": "Python", "uv": "Python",
	"node": "JavaScript", "bun": "JavaScript", "ruby": "Ruby",
}

// exceptions are path prefixes where another language stays, and why.
var exceptions = []struct{ prefix, language, reason string }{
	{"shell/fish/", "Shell", "fish loads only fish"},
	{"shell/nushell/", "Nushell", "nushell loads only nushell"},
	{"editors/doom/", "Emacs Lisp", "Emacs loads only Emacs Lisp"},
	{"terminals/notes/", "Vim Script", "read by Vim"},
	{"tools/irb/", "Ruby", "read by irb"},
	{"bootstrap/bootstrap.sh", "Shell", "runs before any toolchain exists"},
	{"desktop/sketchybar/config.sh", "Shell", "settings that dotbin reads, never run"},
	{"ai/pi/agent/extensions/", "TypeScript", "Pi loads only TypeScript"},
	{"ai/hooks/", "TypeScript", "OMP and Pi load only TypeScript"},
	{"ai/hooks/context.mjs", "JavaScript", "shared by the Pi, OMP and OpenCode adapters"},
	{"ai/plugins/opencode/", "JavaScript", "OpenCode loads only JavaScript"},
	{"tests/pi/", "JavaScript", "tests the adapters above"},

	{"ai/agent-hub/", "TypeScript", "to port to Blood"},
	{"ai/agent-hub/vite.config.mjs", "JavaScript", "goes with the UI above"},
	{"ai/hooks/factory-bridge/", "JavaScript", "to port to Blood"},
	{"desktop/appswitcher/", "Swift", "to port to Rust"},
	{"desktop/sketchybar/helper/", "Swift", "to port to Blood"},
	{"scripts/nanoleaf-sync", "Python", "to port to Blood"},
	{"shell/fish/assets/", "Python", "to port to Blood"},
}

// Skills run on other people's machines too, and vendored code is not ours to rewrite.
var notOurs = []string{"ai/vendor/", "ai/skills/", "ai/pi/agent/skills/", "shell/fish/functions/fisher.fish"}

func main() {
	out, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "  [FAIL] git ls-files:", err)
		os.Exit(1)
	}
	sizes := map[string]int{}
	total, wrong := 0, 0
	for path := range strings.SplitSeq(strings.TrimRight(string(out), "\x00"), "\x00") {
		if hasPrefix(path, notOurs) {
			continue
		}
		language, size := inspect(path)
		if language == "" {
			continue
		}
		sizes[language] += size
		total += size
		if !allowed(path, language) {
			wrong++
			fmt.Fprintf(os.Stderr, "  [FAIL] %s is %s; write it in %s\n", path, language, strings.Join(preferred, ", "))
		}
	}
	printShares(sizes, total)
	if wrong > 0 {
		os.Exit(1)
	}
	fmt.Println("  [OK] Every file is in an allowed language")
}

// inspect returns a file's language and size; "" for data, links and one-line launchers of dotbin.
func inspect(path string) (string, int) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", 0
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return "", 0
	}
	first, _, _ := bytes.Cut(body, []byte("\n"))
	shebang := string(first)
	if strings.HasPrefix(shebang, "#!") && strings.Contains(shebang, "dotbin script") {
		return "", 0
	}
	if language, known := languages[filepath.Ext(path)]; known {
		return language, len(body)
	}
	if !strings.HasPrefix(shebang, "#!") {
		return "", 0
	}
	for _, word := range strings.Fields(strings.TrimPrefix(shebang, "#!")) {
		name := strings.TrimRight(filepath.Base(word), "0123456789.")
		if language, known := interpreters[name]; known {
			return language, len(body)
		}
	}
	return "", 0
}

func allowed(path, language string) bool {
	if slices.Contains(preferred, language) {
		return true
	}
	for _, exception := range exceptions {
		if language == exception.language && strings.HasPrefix(path, exception.prefix) {
			return true
		}
	}
	return false
}

func hasPrefix(path string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(path, prefix) })
}

func printShares(sizes map[string]int, total int) {
	names := make([]string, 0, len(sizes))
	for name := range sizes {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return sizes[b] - sizes[a] })
	for _, name := range names {
		share := 100 * float64(sizes[name]) / float64(total)
		fmt.Printf("  %-11s %5.1f%% %6.0f KB\n", name, share, float64(sizes[name])/1000)
	}
}
