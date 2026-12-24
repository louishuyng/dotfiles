package hub

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const (
	refreshAfter = 20 * time.Second
	maxRecord    = 16 << 20
	maxDepth     = 12
	// Raise it when the stored session shape changes: a cache with another number is rebuilt.
	usageSchemaID = 2
)

var historyRoots = []struct{ agent, path string }{
	{"codex", ".codex/sessions"},
	{"claude", ".claude/projects"},
	{"pi", ".pi/agent/sessions"},
}

// Usage keeps a cache of session summaries and reads only what was appended since.
type Usage struct {
	home, cache string
	timezone    string

	mu          sync.Mutex
	db          *sql.DB
	warnings    []string
	refreshedAt time.Time
}

func NewUsage(home, cache string) *Usage {
	return &Usage{home: home, cache: cache, timezone: timezoneName()}
}

// timezoneName is the IANA name, which Go's time.Local does not reveal.
func timezoneName() string {
	if name := os.Getenv("TZ"); name != "" {
		return name
	}
	target, _ := os.Readlink("/etc/localtime")
	if _, name, ok := strings.Cut(target, "zoneinfo/"); ok {
		return name
	}
	return "UTC"
}

func (u *Usage) Close() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.db != nil {
		u.db.Close()
	}
}

func (u *Usage) open() error {
	if u.db != nil {
		return nil
	}
	if err := os.MkdirAll(u.cache, 0o700); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", filepath.Join(u.cache, "usage.sqlite"))
	if err != nil {
		return err
	}
	db.SetMaxOpenConns(1)
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		db.Close()
		return err
	}
	schema := `CREATE TABLE IF NOT EXISTS files (path TEXT PRIMARY KEY, size INTEGER, mtime REAL, offset INTEGER, data TEXT);
		CREATE TABLE IF NOT EXISTS failures (path TEXT PRIMARY KEY, size INTEGER, mtime REAL, message TEXT);`
	if version != usageSchemaID {
		schema += fmt.Sprintf("DELETE FROM files; PRAGMA user_version = %d;", usageSchemaID)
	}
	if _, err := db.Exec("BEGIN;" + schema + "COMMIT;"); err != nil {
		db.Close()
		return err
	}
	u.db = db
	return nil
}

// historyFile is one session log and what the cache already knows about it.
type historyFile struct {
	agent, path string
	size        int64
	modified    float64
	// offset and state continue an earlier read; state is nil for a full read.
	offset int64
	state  *session
	err    error
}

type cachedFile struct {
	size     int64
	modified float64
	message  string
}

// refresh updates the cache. The caller holds the lock.
func (u *Usage) refresh() error {
	if time.Since(u.refreshedAt) < refreshAfter {
		return nil
	}
	if err := u.open(); err != nil {
		return err
	}
	u.warnings = nil
	known, err := u.cached("SELECT path, size, mtime, '' FROM files")
	if err != nil {
		return err
	}
	failed, err := u.cached("SELECT path, size, mtime, message FROM failures")
	if err != nil {
		return err
	}
	var changed []*historyFile
	active := map[string]bool{}
	for _, root := range historyRoots {
		paths := u.filesUnder(filepath.Join(u.home, root.path), 0)
		if len(paths) == 0 {
			u.warn("%s: no local session history found.", root.agent)
		}
		for _, path := range paths {
			active[path] = true
			info, err := os.Stat(path)
			if err != nil {
				u.warnFile(root.agent, path, err)
				continue
			}
			file := &historyFile{agent: root.agent, path: path, size: info.Size(), modified: milliseconds(info)}
			if old, ok := failed[path]; ok && old.size == file.size && old.modified == file.modified {
				u.warnFile(root.agent, path, errors.New(old.message))
				continue
			}
			old, ok := known[path]
			if ok && old.size == file.size && old.modified == file.modified {
				continue
			}
			if ok && file.size > old.size {
				if err := u.resume(file); err != nil {
					return err
				}
			}
			changed = append(changed, file)
		}
	}
	if err := u.store(changed); err != nil {
		return err
	}
	for _, table := range []struct {
		name  string
		files map[string]cachedFile
	}{{"files", known}, {"failures", failed}} {
		for path := range table.files {
			if !active[path] {
				if _, err := u.db.Exec("DELETE FROM "+table.name+" WHERE path = ?", path); err != nil {
					return err
				}
			}
		}
	}
	u.refreshedAt = time.Now()
	return nil
}

func (u *Usage) warn(format string, args ...any) {
	u.warnings = append(u.warnings, fmt.Sprintf(format, args...))
}

func (u *Usage) warnFile(agent, path string, err error) {
	u.warn("%s: cannot index %s (%s).", agent, filepath.Base(path), err)
}

func milliseconds(info os.FileInfo) float64 {
	at := info.ModTime()
	return float64(at.Unix())*1000 + float64(at.Nanosecond())/1e6
}

func (u *Usage) cached(query string) (map[string]cachedFile, error) {
	rows, err := u.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := map[string]cachedFile{}
	for rows.Next() {
		var path string
		var file cachedFile
		if err := rows.Scan(&path, &file.size, &file.modified, &file.message); err != nil {
			return nil, err
		}
		files[path] = file
	}
	return files, rows.Err()
}

func (u *Usage) filesUnder(root string, depth int) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		if !isMissing(err) {
			u.warn("Cannot read %s: %s", root, err)
		}
		return nil
	}
	if depth > maxDepth {
		return nil
	}
	var files []string
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		if entry.IsDir() {
			files = append(files, u.filesUnder(path, depth+1)...)
		} else if entry.Type().IsRegular() && strings.HasSuffix(path, ".jsonl") {
			files = append(files, path)
		}
	}
	return files
}

func (u *Usage) resume(file *historyFile) error {
	var data []byte
	if err := u.db.QueryRow("SELECT offset, data FROM files WHERE path = ?", file.path).Scan(&file.offset, &data); err != nil {
		return err
	}
	state, err := decodeSession(data)
	if err != nil {
		file.offset = 0
		return nil
	}
	file.state = state
	return nil
}

func decodeSession(data []byte) (*session, error) {
	state := newSession("", "")
	return state, json.Unmarshal(data, state, lenient)
}

// store reads the changed files in parallel and writes them in order in one transaction.
func (u *Usage) store(files []*historyFile) error {
	if len(files) == 0 {
		return nil
	}
	done := make([]chan struct{}, len(files))
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i := range files {
		done[i] = make(chan struct{})
	}
	go func() {
		for i, file := range files {
			slots <- struct{}{}
			go func() {
				file.err = file.read()
				close(done[i])
				<-slots
			}()
		}
	}()
	transaction, err := u.db.Begin()
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	for i, file := range files {
		<-done[i]
		if err := u.save(transaction, file); err != nil {
			return err
		}
		file.state = nil
	}
	return transaction.Commit()
}

func (u *Usage) save(transaction *sql.Tx, file *historyFile) error {
	if file.err != nil {
		u.warnFile(file.agent, file.path, file.err)
		_, err := transaction.Exec("INSERT OR REPLACE INTO failures VALUES (?, ?, ?, ?)", file.path, file.size, file.modified, file.err.Error())
		return err
	}
	data, err := json.Marshal(file.state)
	if err != nil {
		return err
	}
	if _, err := transaction.Exec("INSERT OR REPLACE INTO files VALUES (?, ?, ?, ?, ?)", file.path, file.size, file.modified, file.offset, string(data)); err != nil {
		return err
	}
	_, err = transaction.Exec("DELETE FROM failures WHERE path = ?", file.path)
	return err
}

// read consumes complete lines only: a running agent can leave a partial last line.
func (f *historyFile) read() error {
	if f.state == nil {
		f.state = newSession(f.agent, strings.TrimSuffix(filepath.Base(f.path), ".jsonl"))
	}
	source, err := os.Open(f.path)
	if err != nil {
		return err
	}
	defer source.Close()
	lines := bufio.NewReaderSize(io.NewSectionReader(source, f.offset, f.size-f.offset), 256<<10)
	var long []byte
	for {
		part, err := lines.ReadSlice('\n')
		if err == bufio.ErrBufferFull || len(long) > 0 {
			long = append(long, part...)
			part = long
		}
		if len(part) > maxRecord {
			// shortcut: larger records are skipped; stream them if their metadata is needed.
			return errors.New("Oversized history record")
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		f.offset += int64(len(part))
		if line := bytes.TrimSpace(part); len(line) > 0 && f.state.consume(line) != nil {
			f.state.Errors++
		}
		long = long[:0]
	}
}
