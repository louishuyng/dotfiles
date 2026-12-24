package jsondoc

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const mcpTable = "mcp_servers"

var (
	bareKey       = regexp.MustCompile(`^[-A-Za-z0-9_]+$`)
	tableHeader   = regexp.MustCompile(`^\s*\[`)
	headerComment = regexp.MustCompile(`\s+#.*$`)
	errLayout     = errors.New("Cannot safely edit this TOML layout. Move inline MCP settings into [mcp_servers] tables first.")
)

// ParseTOML keeps the order keys appear in the file.
func ParseTOML(text string) (*Object, error) {
	var raw map[string]any
	meta, err := toml.Decode(text, &raw)
	if err != nil {
		return nil, errors.New("invalid TOML syntax")
	}
	order := map[string]int{}
	for i, key := range meta.Keys() {
		for depth := range key {
			path := strings.Join(key[:depth+1], "\x00")
			if _, seen := order[path]; !seen {
				order[path] = i
			}
		}
	}
	return ordered(raw, "", order).(*Object), nil
}

func ordered(value any, path string, order map[string]int) any {
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		slices.SortFunc(keys, func(a, b string) int {
			if byOrder := order[path+a] - order[path+b]; byOrder != 0 {
				return byOrder
			}
			return strings.Compare(a, b)
		})
		object := NewObject()
		for _, key := range keys {
			object.Set(key, ordered(v[key], path+key+"\x00", order))
		}
		return object
	case []map[string]any:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = ordered(item, path, order)
		}
		return items
	case []any:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = ordered(item, path, order)
		}
		return items
	}
	return value
}

// ReplaceMCPServers swaps the [mcp_servers] tables and leaves every other line, comments
// included, as it was. It parses the result to prove nothing else changed.
func ReplaceMCPServers(text string, servers *Object) (string, error) {
	var kept strings.Builder
	inside := false
	for line := range strings.Lines(text) {
		if tableHeader.MatchString(line) {
			// Parsing the header recognizes quoted keys without matching similarly named tables.
			table, err := ParseTOML(headerComment.ReplaceAllString(strings.TrimSpace(line), "") + "\n")
			inside = err == nil && table.Len() == 1 && table.Has(mcpTable)
		}
		if !inside {
			kept.WriteString(line)
		}
	}
	result := strings.TrimRight(kept.String(), " \t\r\n") + "\n"
	expected, err := ParseTOML(text)
	if err != nil {
		return "", err
	}
	if servers.Len() == 0 {
		// An empty inline table would land inside whichever table comes last.
		expected.Delete(mcpTable)
	} else {
		expected.Set(mcpTable, servers)
		result += "\n" + writeTable("", "", NewObject(mcpTable, servers))
	}
	if parsed, err := ParseTOML(result); err != nil || !Equal(parsed, expected) {
		return "", errLayout
	}
	return result, nil
}

// writeTable lays tables out as @iarna/toml did, which wrote these files before.
func writeTable(prefix, indent string, table *Object) string {
	var parts, nested []string
	for key, value := range table.All() {
		if value == nil {
			continue
		}
		if isInline(value) {
			parts = append(parts, indent+tomlKey(key)+" = "+tomlValue(value, true))
		} else {
			nested = append(nested, key)
		}
	}
	nestedIndent := ""
	if len(parts) > 0 {
		if prefix != "" {
			nestedIndent = indent + "  "
		}
		parts = append(parts, "")
	}
	for _, key := range nested {
		fullKey := prefix + tomlKey(key)
		if list, ok := table.Get(key).([]any); ok {
			var out strings.Builder
			for i, item := range list {
				if i > 0 {
					out.WriteByte('\n')
				}
				object, _ := item.(*Object)
				out.WriteString(nestedIndent + "[[" + fullKey + "]]\n" + writeTable(fullKey+".", nestedIndent, object))
			}
			parts = append(parts, out.String())
			continue
		}
		child := table.Object(key)
		header := ""
		if slices.ContainsFunc(child.Keys(), func(name string) bool { return isInline(child.Get(name)) }) {
			header = nestedIndent + "[" + fullKey + "]\n"
		}
		parts = append(parts, header+writeTable(fullKey+".", nestedIndent, child))
	}
	return strings.Join(parts, "\n")
}

func isInline(value any) bool {
	switch v := value.(type) {
	case *Object:
		return v.Len() == 0
	case []any:
		if len(v) == 0 {
			return true
		}
		_, table := v[0].(*Object)
		return !table
	}
	return true
}

func tomlKey(key string) string {
	if bareKey.MatchString(key) {
		return key
	}
	return basicString(key)
}

func basicString(text string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, c := range text {
		switch c {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteRune(c)
		case '\b':
			out.WriteString(`\b`)
		case '\t':
			out.WriteString(`\t`)
		case '\n':
			out.WriteString(`\n`)
		case '\f':
			out.WriteString(`\f`)
		case '\r':
			out.WriteString(`\r`)
		default:
			if c < 0x20 || c == 0x7f {
				fmt.Fprintf(&out, `\u%04x`, c)
			} else {
				out.WriteRune(c)
			}
		}
	}
	out.WriteByte('"')
	return out.String()
}

func tomlValue(value any, multiline bool) string {
	switch v := value.(type) {
	case string:
		if multiline && strings.Contains(v, "\n") {
			lines := strings.Split(v, "\n")
			for i, line := range lines {
				line = basicString(line)
				lines[i] = line[1 : len(line)-1]
			}
			return `"""` + "\n" + strings.Join(lines, "\n") + `"""`
		}
		if strings.Contains(v, `"`) && !strings.ContainsFunc(v, func(c rune) bool { return c < 0x20 || c == 0x7f || c == '\'' }) {
			return "'" + v + "'"
		}
		return basicString(v)
	case int64:
		return groupDigits(strconv.FormatInt(v, 10))
	case float64:
		return tomlFloat(v)
	case bool:
		return strconv.FormatBool(v)
	case time.Time:
		return v.Format(time.RFC3339Nano)
	case []any:
		return tomlArray(v)
	case *Object:
		if v.Len() == 0 {
			return "{ }"
		}
		pairs := make([]string, 0, v.Len())
		for key, item := range v.All() {
			pairs = append(pairs, tomlKey(key)+" = "+tomlValue(item, false))
		}
		return "{ " + strings.Join(pairs, ", ") + " }"
	}
	return `""`
}

func tomlArray(items []any) string {
	if len(items) == 0 {
		return "[ ]"
	}
	texts := make([]string, len(items))
	for i, item := range items {
		if text, ok := item.(string); ok {
			texts[i] = basicString(text)
		} else {
			texts[i] = tomlValue(item, false)
		}
	}
	line := strings.Join(texts, ", ")
	if len([]rune(line)) > 60 {
		return "[\n  " + strings.Join(texts, ",\n  ") + "\n]"
	}
	return "[ " + line + " ]"
}

func tomlFloat(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	case v == math.Trunc(v) && math.Abs(v) < 1e15:
		return groupDigits(strconv.FormatFloat(v, 'f', -1, 64))
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func groupDigits(text string) string {
	sign, digits := "", text
	if strings.HasPrefix(text, "-") {
		sign, digits = "-", text[1:]
	}
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "_" + digits[at:]
	}
	return sign + digits
}
