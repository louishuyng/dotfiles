package hub

import (
	"path/filepath"
	"slices"
)

type definition struct {
	id, name, icon, color, command, config, url string
	capabilities                                []string
	note                                        string
}

var (
	managed    = []string{"skills", "plugins", "hooks", "instructions", "usage"}
	noFeatures = []string{}
)

const (
	catalogueOnly = "Catalogue entry; configuration and usage integration unavailable."
	extensionOnly = "IDE extension; configure in its native application."
)

var definitions = []definition{
	{"codex", "Codex Desktop", "openai", "#222222", "codex", ".codex", "https://learn.chatgpt.com/docs/codex", managed, "Desktop and CLI share the local Codex configuration."},
	{"claude", "Claude Code", "claude", "#D97757", "claude", ".claude", "https://code.claude.com/docs", managed, "Native configuration and local session history."},
	{"opencode", "OpenCode", "opencode", "#595959", "opencode", ".config/opencode", "https://opencode.ai/v2/docs", managed, "OpenCode v2 plugins and recorded session usage."},
	{"grok", "Grok", "grok", "#222222", "grok", ".grok", "https://grok.com", noFeatures, "SuperGrok web account. Web conversation usage is not exposed in local logs."},
	{"grok-build", "Grok Build", "grok", "#222222", "grok", ".grok", "https://docs.x.ai/build", []string{"skills", "hooks", "instructions"}, "Local coding CLI. Agent Hub syncs skills, instructions, MCP, and hooks. Context policies also go to ~/.grok/rules because Grok ignores hook stdout."},
	{"gemini", "Gemini CLI", "gemini", "#4285F4", "gemini", ".gemini", "https://geminicli.com/docs", []string{"skills", "hooks", "instructions"}, "Shares Agent Skills; Gemini settings hooks remain native."},
	{"copilot", "GitHub Copilot", "githubcopilot", "#6F42C1", "copilot", ".copilot", "https://docs.github.com/en/copilot", []string{"skills", "instructions"}, "Personal skills, global instructions, and explicitly selected project instructions."},
	{"cursor", "Cursor", "cursor", "#222222", "cursor-agent", ".cursor", "https://cursor.com/docs", []string{"skills", "hooks", "instructions"}, "Skill and hook files; IDE billing/usage requires a supported export."},
	{"pi", "Pi", "pi", "#E8A338", "pi", ".pi/agent", "https://github.com/earendil-works/pi", []string{"skills", "instructions", "usage"}, "Native Agent Skills and JSONL session usage."},
	{"goose", "Goose", "goose", "#D8A128", "goose", ".config/goose", "https://block.github.io/goose/docs", noFeatures, "Detected local tool; native configuration adapter is not available yet."},
	{"amp", "Amp", "amp", "#E65039", "amp", ".config/amp", "https://ampcode.com/manual", noFeatures, catalogueOnly},
	{"windsurf", "Windsurf", "windsurf", "#00B9A4", "windsurf", ".codeium/windsurf", "https://docs.windsurf.com", noFeatures, catalogueOnly},
	{"antigravity", "Antigravity", "antigravity", "#4285F4", "agy", ".gemini/antigravity", "https://antigravity.google", noFeatures, catalogueOnly},
	{"cline", "Cline", "cline", "#5666FF", "", ".cline", "https://docs.cline.bot", noFeatures, extensionOnly},
	{"roo", "Roo Code", "roocode", "#B08CFA", "", ".roo", "https://docs.roocode.com", noFeatures, extensionOnly},
	{"kilo", "Kilo Code", "kilocode", "#F7D046", "kilo", ".kilocode", "https://kilo.ai/docs", noFeatures, catalogueOnly},
	{"qwen", "Qwen Code", "qwen", "#615CED", "qwen", ".qwen", "https://qwenlm.github.io/qwen-code-docs", noFeatures, catalogueOnly},
	{"kiro", "Kiro", "kiro", "#8C5CFF", "kiro-cli", ".kiro", "https://kiro.dev/docs", noFeatures, catalogueOnly},
	{"droid", "Factory Droid", "factory", "#E96B35", "droid", ".factory", "https://docs.factory.ai", []string{"instructions"}, "Shared global instructions; native hooks and usage integration remain unavailable."},
	{"aider", "Aider", "aider", "#00A67E", "aider", ".aider.conf.yml", "https://aider.chat/docs", noFeatures, catalogueOnly},
	{"continue", "Continue", "continue", "#383838", "cn", ".continue", "https://docs.continue.dev", noFeatures, "IDE/CLI catalogue entry; native adapter unavailable."},
}

var editors = []string{"cursor", "windsurf", "antigravity", "cline", "roo", "continue"}

// Tool is one agent as the page lists it.
type Tool struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Icon         string   `json:"icon"`
	Color        string   `json:"color"`
	Installed    bool     `json:"installed"`
	Configured   bool     `json:"configured"`
	Kind         string   `json:"kind"`
	URL          string   `json:"url"`
	Capabilities []string `json:"capabilities"`
	Note         string   `json:"note"`
	Subscription string   `json:"subscription,omitempty"`
}

func isKnownTool(id string) bool {
	return slices.ContainsFunc(definitions, func(d definition) bool { return d.id == id })
}

// available is true for an agent with a CLI on PATH or a configuration directory.
func (d definition) available(home string) bool {
	return executable(d.command) != "" || exists(filepath.Join(home, d.config))
}

func listTools(home string) []Tool {
	tools := make([]Tool, len(definitions))
	for i, d := range definitions {
		tool := Tool{
			ID:           d.id,
			Name:         d.name,
			Icon:         "/icons/" + d.icon + ".svg",
			Color:        d.color,
			Installed:    executable(d.command) != "",
			Configured:   exists(filepath.Join(home, d.config)) || d.id == "grok" || d.id == "grok-build",
			Kind:         "Agent",
			URL:          d.url,
			Capabilities: d.capabilities,
			Note:         d.note,
		}
		if slices.Contains(editors, d.id) {
			tool.Kind = "Editor"
		}
		if d.id == "grok" {
			tool.Kind = "Web account"
			tool.Subscription = "SuperGrok"
		}
		tools[i] = tool
	}
	return tools
}
