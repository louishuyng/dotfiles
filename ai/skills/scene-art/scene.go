// Command scene turns one scene script into a preview page or a checked sheet of frames.
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const usage = `usage:
  go run scene.go page   <scene.js> <out.html>   write an offline preview page
  go run scene.go frames <scene.js> <out.png> [seconds ...]
                                                 check the scene and write its frames, four per case or at these times

frames needs Google Chrome. Set CHROME to use another Chromium binary.`

const defaultChrome = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

var consoleLine = regexp.MustCompile(`SCENE (FAIL|INFO|DONE) (.*?)", source:`)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3], os.Args[4:]); err != nil {
		fmt.Fprintln(os.Stderr, "scene:", err)
		os.Exit(1)
	}
}

func run(command, scene, out string, times []string) error {
	switch command {
	case "page":
		page, err := build("page.html", scene)
		if err != nil {
			return err
		}
		return os.WriteFile(out, page, 0o644)
	case "frames":
		return frames(scene, out, times)
	default:
		return fmt.Errorf("unknown command %q\n%s", command, usage)
	}
}

func skillDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(file)
}

func build(shell, scenePath string) ([]byte, error) {
	dir := skillDir()
	page, err := os.ReadFile(filepath.Join(dir, shell))
	if err != nil {
		return nil, err
	}
	fonts, err := fontFaces(filepath.Join(dir, "..", "architect-report", "assets", "fonts"))
	if err != nil {
		return nil, err
	}
	css, err := os.ReadFile(filepath.Join(dir, "scene.css"))
	if err != nil {
		return nil, err
	}
	engine, err := os.ReadFile(filepath.Join(dir, "engine.js"))
	if err != nil {
		return nil, err
	}
	scene, err := os.ReadFile(scenePath)
	if err != nil {
		return nil, err
	}
	if strings.Contains(strings.ToLower(string(scene)), "</script") {
		return nil, fmt.Errorf("%s contains </script, which would end the page's script early", scenePath)
	}
	fill := strings.NewReplacer(
		"/*FONTS*/", fonts,
		"/*CSS*/", string(css),
		"/*ENGINE*/", string(engine),
		"/*SCENE*/", string(scene),
	)
	return []byte(fill.Replace(string(page))), nil
}

func fontFaces(dir string) (string, error) {
	faces := map[int]string{400: "openmono-kinky-400.woff2", 500: "openmono-brand-500.woff2"}
	var css strings.Builder
	for _, weight := range []int{400, 500} {
		data, err := os.ReadFile(filepath.Join(dir, faces[weight]))
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&css, "@font-face{font-family:\"OpenMono Kinky\";font-weight:%d;src:url(data:font/woff2;base64,%s) format(\"woff2\")}\n",
			weight, base64.StdEncoding.EncodeToString(data))
	}
	return css.String(), nil
}

func frames(scene, out string, times []string) error {
	for _, at := range times {
		if _, err := strconv.ParseFloat(at, 64); err != nil {
			return fmt.Errorf("%q is not a time in seconds", at)
		}
	}
	page, err := build("frames.html", scene)
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp("", "scene-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	page = []byte(strings.Replace(string(page), "/*TIMES*/", strings.Join(times, ","), 1))
	pagePath := filepath.Join(temp, "frames.html")
	if err := os.WriteFile(pagePath, page, 0o644); err != nil {
		return err
	}
	target, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	log, err := screenshot(pagePath, target, temp, sheetHeight(len(times)))
	if err != nil {
		return err
	}
	return summarise(log, out)
}

// sheetHeight fits the most cases a scene may have, four frames to a row.
func sheetHeight(times int) int {
	rows := max(1, (times+3)/4)
	return 5*rows*342 + 24
}

func screenshot(page, out, temp string, height int) (string, error) {
	chrome := os.Getenv("CHROME")
	if chrome == "" {
		chrome = defaultChrome
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, chrome,
		"--headless=new",
		"--user-data-dir="+filepath.Join(temp, "profile"),
		"--no-first-run",
		"--hide-scrollbars",
		"--enable-logging=stderr",
		"--virtual-time-budget=20000",
		fmt.Sprintf("--window-size=1960,%d", height),
		"--screenshot="+out,
		"file://"+page,
	)
	log, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("chrome: %w", err)
	}
	return string(log), nil
}

func summarise(log, out string) error {
	failed := false
	done := false
	for _, match := range consoleLine.FindAllStringSubmatch(log, -1) {
		switch match[1] {
		case "DONE":
			done = true
			continue
		case "FAIL":
			failed = true
		}
		fmt.Println(match[1], match[2])
	}
	if !done {
		return errors.New("the scene did not finish drawing")
	}
	fmt.Println("frames:", out)
	if failed {
		return errors.New("fix the lines marked FAIL")
	}
	return nil
}
