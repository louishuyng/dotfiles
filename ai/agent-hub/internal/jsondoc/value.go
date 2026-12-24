// Package jsondoc reads and edits the JSON, JSONC and TOML files coding agents own. Edits
// keep the comments, key order and layout of everything they do not touch.
package jsondoc

import (
	"iter"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Object is a JSON object that remembers key order. Values are nil, bool, string, int64,
// float64, time.Time (TOML only), []any or *Object. Reading from a nil Object is allowed.
type Object struct {
	keys   []string
	values map[string]any
}

// NewObject takes alternating keys and values.
func NewObject(pairs ...any) *Object {
	o := &Object{values: map[string]any{}}
	for i := 0; i < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

func (o *Object) Set(key string, value any) {
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func (o *Object) Delete(key string) {
	if o.Has(key) {
		delete(o.values, key)
		o.keys = slices.DeleteFunc(o.keys, func(k string) bool { return k == key })
	}
}

func (o *Object) Has(key string) bool {
	if o == nil {
		return false
	}
	_, ok := o.values[key]
	return ok
}

func (o *Object) Get(key string) any {
	if o == nil {
		return nil
	}
	return o.values[key]
}

func (o *Object) Len() int {
	if o == nil {
		return 0
	}
	return len(o.keys)
}

func (o *Object) Keys() []string {
	if o == nil {
		return nil
	}
	return slices.Clone(o.keys)
}

func (o *Object) All() iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		for _, key := range o.Keys() {
			if !yield(key, o.values[key]) {
				return
			}
		}
	}
}

// Object returns the object at key, or nil when it holds something else.
func (o *Object) Object(key string) *Object {
	value, _ := o.Get(key).(*Object)
	return value
}

func (o *Object) Array(key string) []any {
	value, _ := o.Get(key).([]any)
	return value
}

func (o *Object) String(key string) string {
	value, _ := o.Get(key).(string)
	return value
}

// IsFalse and IsTrue tell an explicit boolean from a missing one.
func (o *Object) IsFalse(key string) bool { return o.Get(key) == false }
func (o *Object) IsTrue(key string) bool  { return o.Get(key) == true }

func (o *Object) MarshalJSON() ([]byte, error) { return []byte(Stringify(o)), nil }

// Clone copies nested objects and arrays.
func Clone(value any) any {
	switch v := value.(type) {
	case *Object:
		if v == nil {
			return v
		}
		copied := &Object{keys: slices.Clone(v.keys), values: maps.Clone(v.values)}
		for key, item := range copied.values {
			copied.values[key] = Clone(item)
		}
		return copied
	case []any:
		copied := make([]any, len(v))
		for i, item := range v {
			copied[i] = Clone(item)
		}
		return copied
	}
	return value
}

// Equal ignores key order and the integer or float spelling of a number.
func Equal(a, b any) bool {
	switch x := a.(type) {
	case *Object:
		y, ok := b.(*Object)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for key, value := range x.All() {
			if !y.Has(key) || !Equal(value, y.Get(key)) {
				return false
			}
		}
		return true
	case []any:
		y, ok := b.([]any)
		return ok && slices.EqualFunc(x, y, Equal)
	case time.Time:
		y, ok := b.(time.Time)
		return ok && x.Equal(y)
	case int64:
		if y, ok := b.(float64); ok {
			return float64(x) == y
		}
	case float64:
		if y, ok := b.(int64); ok {
			return x == float64(y)
		}
	}
	return reflect.DeepEqual(a, b)
}

// Stringify writes compact JSON the way JSON.stringify does: no HTML escaping.
func Stringify(value any) string {
	var out strings.Builder
	write(&out, value, "", "")
	return out.String()
}

// Pretty indents by two spaces.
func Pretty(value any) string {
	var out strings.Builder
	write(&out, value, "  ", "\n")
	return out.String()
}

func write(out *strings.Builder, value any, indent, line string) {
	colon := ":"
	if indent != "" {
		colon = ": "
	}
	switch v := value.(type) {
	case *Object:
		if v.Len() == 0 {
			out.WriteString("{}")
			return
		}
		out.WriteByte('{')
		for i, key := range v.keys {
			if i > 0 {
				out.WriteByte(',')
			}
			out.WriteString(line)
			if indent != "" {
				out.WriteString(indent)
			}
			quote(out, key)
			out.WriteString(colon)
			write(out, v.values[key], indent, line+indent)
		}
		out.WriteString(line)
		out.WriteByte('}')
	case []any:
		if len(v) == 0 {
			out.WriteString("[]")
			return
		}
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteByte(',')
			}
			out.WriteString(line)
			out.WriteString(indent)
			write(out, item, indent, line+indent)
		}
		out.WriteString(line)
		out.WriteByte(']')
	case string:
		quote(out, v)
	case bool:
		out.WriteString(strconv.FormatBool(v))
	case int64:
		out.WriteString(strconv.FormatInt(v, 10))
	case int:
		out.WriteString(strconv.Itoa(v))
	case float64:
		out.WriteString(number(v))
	case time.Time:
		quote(out, v.Format(time.RFC3339Nano))
	case []string:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = item
		}
		write(out, items, indent, line)
	default:
		out.WriteString("null")
	}
}

func number(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "null"
	}
	if size := math.Abs(v); size != 0 && (size >= 1e21 || size < 1e-6) {
		text := strconv.FormatFloat(v, 'e', -1, 64)
		return strings.NewReplacer("e-0", "e-", "e+0", "e+").Replace(text)
	}
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func quote(out *strings.Builder, text string) {
	const hex = "0123456789abcdef"
	out.WriteByte('"')
	start := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= 0x20 && c != '"' && c != '\\' {
			continue
		}
		out.WriteString(text[start:i])
		start = i + 1
		switch c {
		case '"', '\\':
			out.WriteByte('\\')
			out.WriteByte(c)
		case '\b':
			out.WriteString(`\b`)
		case '\f':
			out.WriteString(`\f`)
		case '\n':
			out.WriteString(`\n`)
		case '\r':
			out.WriteString(`\r`)
		case '\t':
			out.WriteString(`\t`)
		default:
			out.WriteString(`\u00`)
			out.WriteByte(hex[c>>4])
			out.WriteByte(hex[c&15])
		}
	}
	out.WriteString(text[start:])
	out.WriteByte('"')
}
