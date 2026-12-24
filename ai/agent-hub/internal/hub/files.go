// Package hub manages the configuration, skills, MCP servers and usage history of the coding
// agents on this Mac, and serves them to the Agent Hub page.
package hub

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxDocument = 2 << 20

func hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func newID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func isoTime(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isMissing(err error) bool { return errors.Is(err, fs.ErrNotExist) }

// executable looks a command up on PATH and returns "" when it is not there.
func executable(name string) string {
	if name == "" {
		return ""
	}
	for _, directory := range filepath.SplitList(os.Getenv("PATH")) {
		file := filepath.Join(directory, name)
		if info, err := os.Stat(file); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return file
		}
	}
	return ""
}

// readOptional returns nil for a file that does not exist.
func readOptional(path string) (*string, error) {
	content, err := os.ReadFile(path)
	if isMissing(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	text := string(content)
	return &text, nil
}

func readOr(path, fallback string) (string, error) {
	content, err := readOptional(path)
	return orElse(content, fallback), err
}

// orElse also replaces an empty file, which is not valid JSON.
func orElse(content *string, fallback string) string {
	if content == nil || *content == "" {
		return fallback
	}
	return *content
}

func sameContent(a, b *string) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// resolve follows every symlink on the way to a file that may not exist yet.
func resolve(path string) (string, error) {
	var missing []string
	for current := path; ; current = filepath.Dir(current) {
		real, err := filepath.EvalSymlinks(current)
		if err == nil {
			return filepath.Join(append([]string{real}, missing...)...), nil
		}
		if !isMissing(err) || current == filepath.Dir(current) {
			return "", err
		}
		missing = append([]string{filepath.Base(current)}, missing...)
	}
}

func realOr(path, fallback string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return fallback
}

func inside(root, path string) bool {
	return strings.HasPrefix(path, root+string(filepath.Separator))
}

func insideAny(roots []string, path string) bool {
	for _, root := range roots {
		if inside(root, path) {
			return true
		}
	}
	return false
}

// linksTo reports whether path is a symlink that points straight at target.
func linksTo(path, target string) bool {
	link, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(link) {
		link = filepath.Join(filepath.Dir(path), link)
	}
	return filepath.Clean(link) == target
}

// removeFile is silent about a file that is already gone.
func removeFile(path string) error {
	if err := os.Remove(path); !isMissing(err) {
		return err
	}
	return nil
}

// writeAtomic replaces a file in one rename and keeps its permissions.
func writeAtomic(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	mode := fs.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	temporary := path + ".agent-hub-" + newID()
	defer os.Remove(temporary)
	file, err := os.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = file.WriteString(content)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}
