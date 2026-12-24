// Agent Hub shows and synchronises the configuration, skills, MCP servers and usage of the
// coding agents on this Mac.
package main

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"dotfiles/agent-hub/internal/hub"
	"dotfiles/agent-hub/internal/jsondoc"
)

const usage = `Usage: agent-hub [-root <dotfiles>] <command>

  serve                          run the web application on 127.0.0.1 (PORT, default 4310)
  setup [--strict-plugins]       apply the global settings and the shared skill library
  service <action>               install, clean-url, status, restart, uninstall, restore-skills
  vendor update <name> [ref]     update a plugin copied into ai/vendor
  hook <agent> <id> <event>      print one shared context as a native hook result
  context <agent>                print every shared context of an agent as a JSON array
`

func main() {
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	home, err := os.UserHomeDir()
	if err != nil {
		fail(err)
	}
	root := flag.String("root", filepath.Join(home, ".dotfiles"), "dotfiles repository")
	flag.Parse()
	// The root ends up in hook commands and login services, which run from other folders.
	absolute, err := filepath.Abs(*root)
	if err != nil {
		fail(err)
	}
	command := command{home: home, root: absolute, data: filepath.Join(home, ".local/share/agent-hub"), arguments: flag.Args()}
	if err := command.run(); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

type command struct {
	home, root, data string
	arguments        []string
}

func (c command) argument(at int) string {
	if at < len(c.arguments) {
		return c.arguments[at]
	}
	return ""
}

func (c command) run() error {
	switch c.argument(0) {
	case "serve":
		return c.serve()
	case "setup":
		return c.setup(slices.Contains(c.arguments, "--strict-plugins"))
	case "service":
		return hub.NewService(c.home, c.root, c.data).Run(c.argument(1))
	case "vendor":
		return c.updateVendor()
	case "hook":
		output, err := hub.HookOutput(c.root, c.argument(1), c.argument(2), c.argument(3))
		if err == nil {
			fmt.Println(jsondoc.Stringify(output))
		}
		return err
	case "context":
		contexts, err := hub.HookContexts(c.root, c.argument(1), "")
		if err == nil {
			fmt.Println(jsondoc.Stringify(contexts))
		}
		return err
	}
	flag.Usage()
	os.Exit(2)
	return nil
}

func (c command) codex() *hub.CodexClient { return &hub.CodexClient{Home: c.home, Executable: "codex"} }

func (c command) serve() error {
	server, err := hub.NewServer(c.home, c.root, c.data, c.codex())
	if err != nil {
		return err
	}
	defer server.Close()
	go server.Maintain()
	address := "127.0.0.1:" + cmp.Or(os.Getenv("PORT"), "4310")
	listener := &http.Server{Addr: address, Handler: server, ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		grace, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		listener.Shutdown(grace)
	}()
	fmt.Println("Agent Hub listening on " + address)
	if err := listener.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (c command) setup(strictPlugins bool) error {
	codex := c.codex()
	defer codex.Close()
	config, err := hub.NewConfig(c.home, c.root, c.data, codex)
	if err != nil {
		return err
	}
	result, err := hub.Setup(config, strictPlugins)
	if err != nil {
		return err
	}
	if err := json.MarshalWrite(os.Stdout, result, jsontext.WithIndent("  ")); err != nil {
		return err
	}
	fmt.Println()
	return nil
}

func (c command) updateVendor() error {
	name := c.argument(2)
	if c.argument(1) != "update" || name == "" {
		return errors.New("Use: agent-hub vendor update <name> [ref]")
	}
	vendors := hub.NewVendors(c.home, c.root, c.data)
	plan, err := vendors.Preview(name, c.argument(3))
	if err != nil {
		return err
	}
	fmt.Printf("%s: %s (%.7s) -> %s (%.7s), %d file(s) changed\n", name, plan.From.Version, plan.From.Commit, plan.Version, plan.Commit, len(plan.Changes))
	for _, change := range plan.Changes {
		fmt.Printf("  %-7s %s\n", change.Status, change.Path)
	}
	if _, err := vendors.Apply(name, plan.ID); err != nil {
		return err
	}
	fmt.Println("Review the vendor diff before committing: vendored prompts run in every agent.")
	fmt.Println("Native plugins were not touched; they install upstream latest, so sync them from Agent Hub after review.")
	return nil
}
