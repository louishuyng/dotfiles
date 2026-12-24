package hub

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"dotfiles/agent-hub/internal/jsondoc"
)

const (
	appLabel         = "dev.agent-hub"
	proxyLabel       = "dev.agent-hub.proxy"
	systemProxyLabel = "sh.portless.proxy"
	systemProxyFile  = "/Library/LaunchDaemons/" + systemProxyLabel + ".plist"
	cleanAddress     = "http://agent-hub.localhost"
	portAddress      = "http://agent-hub.localhost:1355"

	serviceUsage = "Use: agent-hub service install|clean-url|status|restart|uninstall|restore-skills"
)

var (
	jobState       = regexp.MustCompile(`state = (\w+)`)
	proxyStateFile = regexp.MustCompile(`<key>PORTLESS_STATE_DIR</key>\s*<string>([^<]*)</string>`)
)

// Service manages the login jobs: Agent Hub itself and the Portless proxy that names it.
type Service struct {
	home, root, data string
}

func NewService(home, root, data string) *Service { return &Service{home, root, data} }

func (s *Service) app() string       { return filepath.Join(s.root, "ai/agent-hub") }
func (s *Service) logs() string      { return filepath.Join(s.data, "logs") }
func (s *Service) proxyData() string { return filepath.Join(s.data, "portless") }

func (s *Service) plistFile(label string) string {
	return filepath.Join(s.home, "Library/LaunchAgents", label+".plist")
}

func userJob(label string) string { return fmt.Sprintf("gui/%d/%s", os.Getuid(), label) }

func (s *Service) address() string {
	state, err := readObject(filepath.Join(s.data, "state.json"))
	if err != nil || state.String("serviceUrl") == "" {
		return portAddress
	}
	return state.String("serviceUrl")
}

// ServiceStatus tells the page how it is being run.
type ServiceStatus struct {
	Installed bool   `json:"installed"`
	Running   bool   `json:"running"`
	URL       string `json:"url"`
	LogPath   string `json:"logPath"`
}

func (s *Service) status() ServiceStatus {
	status := ServiceStatus{Installed: exists(s.plistFile(appLabel)), URL: s.address(), LogPath: s.logs()}
	if status.Installed {
		status.Running = printedState(userJob(appLabel)) == "running"
	}
	return status
}

func printedState(job string) string {
	output, err := runCommand(2*time.Second, "/bin/launchctl", "print", job)
	match := jobState.FindStringSubmatch(output)
	if err != nil || match == nil {
		return "not loaded"
	}
	return match[1]
}

func launch(arguments ...string) error {
	output, err := exec.Command("/bin/launchctl", arguments...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl %s failed: %s", arguments[0], strings.TrimSpace(string(output)+" "+err.Error()))
	}
	return nil
}

func isLoaded(job string) bool { return exec.Command("/bin/launchctl", "print", job).Run() == nil }

// unload waits for the old job to leave, because launchd refuses to start its replacement.
func unload(label string) error {
	exec.Command("/bin/launchctl", "bootout", userJob(label)).Run()
	for range 30 {
		if !isLoaded(userJob(label)) {
			time.Sleep(500 * time.Millisecond)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return fmt.Errorf("The previous %s job is still unloading. Check its logs before reinstalling.", label)
}

// Run performs one service command.
func (s *Service) Run(command string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("The login service supports macOS only. Run agent-hub serve on other platforms.")
	}
	isClean := s.address() == cleanAddress
	switch command {
	case "status":
		s.printStatus(isClean)
		return nil
	case "restart":
		return s.restart(isClean)
	case "uninstall":
		return s.uninstall(isClean)
	case "restore-skills":
		if err := RestoreSkills(s.home, s.root, s.data); err != nil {
			return err
		}
		fmt.Println("Original skill roots restored.")
		return nil
	case "install":
		return s.install(isClean, false)
	case "clean-url":
		return s.install(true, true)
	}
	return errors.New(serviceUsage)
}

func (s *Service) printStatus(isClean bool) {
	proxy := userJob(proxyLabel)
	label := proxyLabel
	if isClean {
		proxy = "system/" + systemProxyLabel
		label = systemProxyLabel
	}
	fmt.Printf("%s: %s\n", label, printedState(proxy))
	fmt.Printf("%s: %s\n", appLabel, printedState(userJob(appLabel)))
	fmt.Printf("URL: %s\nLogs: %s\n", s.address(), s.logs())
}

func (s *Service) restart(isClean bool) error {
	if !isClean {
		if err := launch("kickstart", "-k", userJob(proxyLabel)); err != nil {
			return err
		}
	}
	if err := launch("kickstart", "-k", userJob(appLabel)); err != nil {
		return err
	}
	fmt.Println("Agent Hub restarted.")
	return nil
}

func (s *Service) uninstall(isClean bool) error {
	if isClean && exists(systemProxyFile) {
		if !s.ownsSystemProxy() {
			return errors.New("The system Portless service belongs to another setup; refusing to remove it.")
		}
		portless, err := findPortless()
		if err != nil {
			return err
		}
		if err := portless.run([]string{"PORTLESS_STATE_DIR=" + s.proxyData()}, "service", "uninstall"); err != nil {
			return err
		}
	}
	for _, label := range []string{appLabel, proxyLabel} {
		exec.Command("/bin/launchctl", "bootout", userJob(label)).Run()
		if err := removeFile(s.plistFile(label)); err != nil {
			return err
		}
	}
	fmt.Println("Login services removed. Configuration, skills, backups, and usage cache are preserved.")
	return nil
}

func (s *Service) ownsSystemProxy() bool {
	content, _ := os.ReadFile(systemProxyFile)
	return ownsProxy(string(content), s.proxyData())
}

func ownsProxy(content, stateFolder string) bool {
	match := proxyStateFile.FindStringSubmatch(content)
	return match != nil && match[1] == escape(stateFolder)
}

// portless is a Node program, started by path because launchd has no shell setup.
type portless struct{ node, script string }

func findPortless() (portless, error) {
	command := executable("portless")
	if command == "" {
		return portless{}, errors.New("Portless is missing. Install Portless before continuing.")
	}
	script, err := filepath.EvalSymlinks(command)
	if err != nil {
		return portless{}, err
	}
	// A version manager's shim is not Node itself, so ask Node where it lives.
	node, err := runCommand(shortWait, "node", "-p", "process.execPath")
	if err != nil {
		return portless{}, errors.New("Node is missing. Portless needs it.")
	}
	return portless{strings.TrimSpace(node), script}, nil
}

func (p portless) run(environment []string, arguments ...string) error {
	command := exec.Command(p.node, append([]string{p.script}, arguments...)...)
	command.Env = append(os.Environ(), environment...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}

func (s *Service) installSystemProxy(portless portless, replace bool) error {
	if exists(systemProxyFile) && !s.ownsSystemProxy() {
		return errors.New("An existing system Portless service belongs to another setup; refusing to replace it.")
	}
	if !replace && exists(systemProxyFile) && isLoaded("system/"+systemProxyLabel) {
		return nil
	}
	return portless.run([]string{"PORTLESS_SYNC_HOSTS=0", "PORTLESS_LAN=0"}, "service", "install", "--no-tls", "--port", "80", "--state-dir", s.proxyData())
}

func (s *Service) install(isClean, replaceProxy bool) error {
	if !exists(filepath.Join(s.app(), "dist/index.html")) {
		return errors.New("Run npm run build in ai/agent-hub before installing the service.")
	}
	binary := filepath.Join(s.home, binaryPath)
	if !exists(binary) {
		return fmt.Errorf("Build Agent Hub to %s before installing the service.", binary)
	}
	portless, err := findPortless()
	if err != nil {
		return err
	}
	if isClean {
		if err := s.installSystemProxy(portless, replaceProxy); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(s.logs(), 0o700); err != nil {
		return err
	}
	job := loginJob{directory: s.app(), logs: s.logs(), environment: s.environment(portless, isClean)}
	if isClean {
		if err := unload(proxyLabel); err != nil {
			return err
		}
		if err := removeFile(s.plistFile(proxyLabel)); err != nil {
			return err
		}
	} else {
		job.label = proxyLabel
		job.arguments = []string{portless.node, portless.script, "proxy", "start", "--foreground", "--no-tls", "--port", "1355"}
		if err := s.start(job); err != nil {
			return err
		}
	}
	job.label = appLabel
	job.arguments = []string{portless.node, portless.script, "agent-hub", binary, "-root", s.root, "serve"}
	if err := s.start(job); err != nil {
		return err
	}
	return s.recordAddress(isClean)
}

func (s *Service) environment(portless portless, isClean bool) [][2]string {
	port := "1355"
	if isClean {
		port = "80"
	}
	path := []string{filepath.Dir(portless.node), filepath.Join(s.home, ".local/bin"), "/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin"}
	return [][2]string{
		{"PATH", strings.Join(path, ":")},
		{"PORTLESS_STATE_DIR", s.proxyData()},
		{"PORTLESS_PORT", port},
		{"PORTLESS_HTTPS", "0"},
		{"PORTLESS_SYNC_HOSTS", "0"},
	}
}

func (s *Service) recordAddress(isClean bool) error {
	address := portAddress
	if isClean {
		address = cleanAddress
	}
	file := filepath.Join(s.data, "state.json")
	state, err := readObject(file)
	if err != nil {
		return err
	}
	state.Set("serviceUrl", address)
	if err := writeAtomic(file, jsondoc.Pretty(state)); err != nil {
		return err
	}
	fmt.Printf("Agent Hub starts at login and restarts after failures.\nURL: %s\nLogs: %s\n", address, s.logs())
	return nil
}

func (s *Service) start(job loginJob) error {
	file := s.plistFile(job.label)
	existing, err := readOptional(file)
	if err != nil {
		return err
	}
	if existing != nil && !strings.Contains(*existing, "<string>"+escape(job.label)+"</string>") {
		return fmt.Errorf("Existing service file does not belong to Agent Hub: %s", file)
	}
	if err := writeAtomic(file, job.plist()); err != nil {
		return err
	}
	if output, err := exec.Command("/usr/bin/plutil", "-lint", file).CombinedOutput(); err != nil {
		return errors.New(strings.TrimSpace(string(output)))
	}
	if err := unload(job.label); err != nil {
		return err
	}
	if err := launch("enable", userJob(job.label)); err != nil {
		return err
	}
	return launch("bootstrap", fmt.Sprintf("gui/%d", os.Getuid()), file)
}

type loginJob struct {
	label       string
	arguments   []string
	directory   string
	environment [][2]string
	logs        string
}

func escape(text string) string {
	var out strings.Builder
	xml.EscapeText(&out, []byte(text))
	return out.String()
}

func (j loginJob) plist() string {
	var arguments, environment strings.Builder
	for _, argument := range j.arguments {
		fmt.Fprintf(&arguments, "<string>%s</string>", escape(argument))
	}
	for _, variable := range j.environment {
		fmt.Fprintf(&environment, "<key>%s</key><string>%s</string>", escape(variable[0]), escape(variable[1]))
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>%s</string>
<key>ProgramArguments</key><array>%s</array>
<key>WorkingDirectory</key><string>%s</string>
<key>EnvironmentVariables</key><dict>%s</dict>
<key>RunAtLoad</key><true/><key>KeepAlive</key><true/><key>ThrottleInterval</key><integer>10</integer>
<key>ProcessType</key><string>Background</string>
<key>StandardOutPath</key><string>%s</string>
<key>StandardErrorPath</key><string>%s</string>
</dict></plist>
`, escape(j.label), arguments.String(), escape(j.directory), environment.String(), escape(filepath.Join(j.logs, j.label+".log")), escape(filepath.Join(j.logs, j.label+".error.log")))
}
