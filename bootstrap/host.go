package main

import (
	"os"
	"os/exec"
	"slices"
	"strings"
)

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func addToPath(folders ...string) {
	_ = os.Setenv("PATH", strings.Join(append(folders, os.Getenv("PATH")), ":"))
}

func installed(program string) bool {
	_, err := exec.LookPath(program)
	return err == nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// sameFile follows links, so it also tells whether a link already points at its source.
func sameFile(a, b string) bool {
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}

func linksTo(path, target string) bool {
	found, err := os.Readlink(path)
	return err == nil && found == target
}

func isTerminal() bool {
	for _, file := range []*os.File{os.Stdin, os.Stdout} {
		info, err := file.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice == 0 || info.Name() == "null" {
			return false
		}
	}
	return true
}

// quote writes a word the way a shell reads it back, so a printed command can be pasted.
func quote(word string) string {
	if word == "" {
		return "''"
	}
	var out strings.Builder
	for i, char := range word {
		special := strings.ContainsRune(" '\"\\|&;()<>!{}*[]?^$`,", char)
		if special || i == 0 && (char == '#' || char == '~') {
			out.WriteByte('\\')
		}
		out.WriteRune(char)
	}
	return out.String()
}

func quoteAll(words []string) string {
	quoted := slices.Clone(words)
	for i, word := range words {
		quoted[i] = quote(word)
	}
	return strings.Join(quoted, " ")
}
