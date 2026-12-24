package jsondoc

import (
	"strings"
)

const indentUnit = "  "

type change struct {
	start, end int
	text       string
}

func (c change) apply(text string) string { return text[:c.start] + c.text + text[c.end:] }

// Edit sets the value at path and reformats only the lines it touched. The result matches
// jsonc-parser's modify, which wrote these files before, so a sync leaves no stray diffs.
func Edit(text string, path []string, value any) (string, error) {
	root, err := parseTree(text, true)
	if err != nil {
		return "", errObject
	}
	parent := root
	for depth, key := range path {
		if _, ok := parent.value.(*Object); !ok {
			return "", errObject
		}
		child := parent.find(key)
		if child == nil {
			for i := len(path) - 1; i > depth; i-- {
				value = NewObject(path[i], value)
			}
			return reformat(text, parent.insert(key, value)), nil
		}
		parent = child
	}
	return reformat(text, change{parent.start, parent.end, Stringify(value)}), nil
}

func (n *node) find(key string) *node {
	for _, m := range n.members {
		if m.key == key {
			return m.node
		}
	}
	return nil
}

func (n *node) insert(key string, value any) change {
	property := Stringify(key) + ": " + Stringify(value)
	if len(n.members) == 0 {
		return change{n.start + 1, n.start + 1, property}
	}
	last := n.members[len(n.members)-1].node.end
	return change{last, last, "," + property}
}

func reformat(text string, edit change) string {
	text2 := edit.apply(text)
	begin, stop := edit.start, edit.start+len(edit.text)
	if edit.start == edit.end {
		begin, stop = lineBounds(text2, begin, stop)
	}
	changes := format(text2, begin, stop)
	for i := len(changes) - 1; i >= 0; i-- {
		text2 = changes[i].apply(text2)
	}
	return text2
}

func lineBounds(text string, begin, stop int) (int, int) {
	for begin > 0 && !isEOL(text[begin-1]) {
		begin--
	}
	for stop < len(text) && !isEOL(text[stop]) {
		stop++
	}
	return begin, stop
}

// formatter walks token pairs and rewrites the white space between them.
type formatter struct {
	scanner
	document         string
	base             int // where the scanned lines start in the document
	begin, stop      int
	eol              string
	baseIndent       int
	indent           int
	broke, malformed bool
	changes          []change
}

func format(document string, begin, stop int) []change {
	from, to := lineBounds(document, begin, stop)
	f := &formatter{
		scanner: scanner{text: document[from:to]}, document: document, base: from,
		begin: begin, stop: stop, eol: eolOf(document),
	}
	f.baseIndent = indentLevel(f.scanner.text)
	first := f.scan()
	if first.kind != end {
		f.replace(strings.Repeat(indentUnit, f.baseIndent), 0, first.start)
	}
	for first.kind != end {
		gapStart := first.end
		second := f.scan()
		gap, commentBreak := "", false
		for !f.broke && second.kind.isComment() {
			f.replace(" ", gapStart, second.start)
			gapStart = second.end
			commentBreak = second.kind == lineComment
			gap = ""
			if commentBreak {
				gap = f.newLine()
			}
			second = f.scan()
		}
		gap = f.gap(first.kind, second.kind, gap, commentBreak)
		f.replace(gap, gapStart, second.start)
		first = second
	}
	return f.changes
}

func (f *formatter) scan() token {
	t := f.next()
	f.broke = false
	for t.kind == space || t.kind == lineBreak {
		f.broke = f.broke || t.kind == lineBreak
		t = f.next()
	}
	f.malformed = t.kind == unknown || t.bad
	return t
}

func (f *formatter) newLine() string {
	return f.eol + strings.Repeat(indentUnit, max(0, f.baseIndent+f.indent))
}

func (f *formatter) replace(gap string, start, stop int) {
	start, stop = start+f.base, stop+f.base
	if f.malformed || start >= f.stop || stop <= f.begin || f.document[start:stop] == gap {
		return
	}
	f.changes = append(f.changes, change{start, stop, gap})
}

func (f *formatter) gap(first, second kind, gap string, commentBreak bool) string {
	if second == closeBrace || second == closeBracket {
		opener := openBrace
		if second == closeBracket {
			opener = openBracket
		}
		if first == opener {
			return gap
		}
		f.indent--
		return f.newLine()
	}
	switch first {
	case openBrace, openBracket:
		f.indent++
		gap = f.newLine()
	case comma, lineComment:
		gap = f.newLine()
	case blockComment:
		if f.broke {
			gap = f.newLine()
		} else if !commentBreak {
			gap = " "
		}
	case colon:
		if !commentBreak {
			gap = " "
		}
	case stringLiteral:
		if second == colon && !commentBreak {
			gap = ""
		}
	case nullWord, trueWord, falseWord, numberLiteral, closeBrace, closeBracket:
		if second.isComment() && !commentBreak {
			gap = " "
		} else if second != comma && second != end {
			f.malformed = true
		}
	case unknown:
		f.malformed = true
	}
	if f.broke && second.isComment() {
		gap = f.newLine()
	}
	if second == end {
		gap = ""
	}
	return gap
}

func indentLevel(line string) int {
	width := 0
	for _, c := range line {
		switch c {
		case ' ':
			width++
		case '\t':
			width += len(indentUnit)
		default:
			return width / len(indentUnit)
		}
	}
	return width / len(indentUnit)
}

func eolOf(text string) string {
	at := strings.IndexAny(text, "\r\n")
	if at >= 0 && text[at] == '\r' {
		if strings.HasPrefix(text[at:], "\r\n") {
			return "\r\n"
		}
		return "\r"
	}
	return "\n"
}
