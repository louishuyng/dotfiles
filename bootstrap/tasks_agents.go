package main

import "os/exec"

func aiTask(s *setup) {
	s.linkHome("ai/config/native-omp.yml", ".omp/agent/config.yml")
	s.linkHome("ai/config/native-omp-keybindings.yml", ".omp/agent/keybindings.yml")
	s.linkHome("ai/config/native-omp-mcp.json", ".omp/agent/mcp.json")
	s.linkHome("ai/AGENTS.md", ".omp/agent/AGENTS.md")
	s.linkSkills("omp", s.inHome(".omp/agent/skills"))
	s.linkConfig("ai/opencode/opencode.jsonc", "opencode/opencode.jsonc")
	s.linkConfig("ai/opencode/agents", "opencode/agents")
	s.linkSkills("opencode", s.config+"/opencode/skills")
	s.linkConfig("ai/opencode/AGENTS.md", "opencode/AGENTS.md")
	s.linkConfig("ai/opencode/.i-have-adhd-always", "opencode/.i-have-adhd-always")
	s.linkSkills("claude", s.inHome(".claude/skills"))
	s.linkHome("ai/AGENTS.md", ".claude/CLAUDE.md")
	s.linkHome("ai/RTK.md", ".codex/RTK.md") // ai/AGENTS.md imports it
	switch s.platform {
	case "mac":
		s.casks("claude-code@latest")
		s.packages("opencode", "rtk-ai/tap/rtk")
		if !installed("codex") {
			s.casks("codex")
		}
	case "arch":
		s.packages("opencode")
		s.aur("claude-code", "openai-codex-bin", "rtk-bin")
	}
	s.linkConfig("ai/config/ccstatusline.json", "ccstatusline/settings.json")
	s.linkHome("ai/pi", ".pi")
}

// linkSkills leaves a skills folder that Agent Hub already manages alone.
func (s *setup) linkSkills(agent, target string) {
	if !linksTo(target, s.inHome(".local/share/agent-hub/skills/"+agent)) {
		s.link(s.inRepo("ai/skills"), target)
	}
}

func agentHubTask(s *setup) {
	if !s.dryRun {
		s.needForAgentHub()
	}
	if s.linksOnly {
		return
	}
	folder := s.inRepo("ai/agent-hub")
	hub := s.inHome(".local/bin/agent-hub")
	s.run("npm", "--prefix", folder, "ci", "--no-audit", "--no-fund")
	s.run("npm", "--prefix", folder, "run", "build")
	server := folder + "/server"
	compiler := s.bloodCompiler(server)
	s.runIn(server, compiler, "pkg", "fetch")
	s.run("mkdir", "-p", s.inHome(".local/bin"))
	s.bloodBuild(compiler, server, "hub.main", hub, "--release")
	s.run(hub, "-root", s.repo, "setup")
	s.run(hub, "-root", s.repo, "service", "install")
	if !exists("/Applications/CuaDriver.app/Contents/MacOS/cua-driver") {
		s.cuaDriver()
	}
}

func (s *setup) needForAgentHub() {
	for _, need := range [][2]string{{"node", "Node 24+"}, {"portless", "Portless"}} {
		if !installed(need[0]) {
			s.fail("Install %s before setting up Agent Hub.", need[1])
		}
	}
	oldNode := `if (Number(process.versions.node.split(".")[0]) < 24) process.exit(1)`
	if s.err == nil && exec.Command("node", "-e", oldNode).Run() != nil {
		s.fail("Agent Hub requires Node 24+.")
	}
}

// cuaDriver skips the installer's own agent wiring: Agent Hub owns the MCP entries (ai/config/shared-setup.json).
func (s *setup) cuaDriver() {
	script := s.cache + "/cua-driver-install.sh"
	s.run("mkdir", "-p", s.cache)
	s.run("curl", "-fsSL", "https://cua.ai/driver/install.sh", "-o", script)
	s.run("env", "CUA_TELEMETRY_ENABLED=0", "/bin/bash", script, "--no-connect", "--no-modify-path", "--no-test")
	s.info("Grant Cua Driver access: cua-driver permissions grant")
}
