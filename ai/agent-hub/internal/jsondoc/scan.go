package jsondoc

import "strings"

type kind int

const (
	unknown kind = iota
	openBrace
	closeBrace
	openBracket
	closeBracket
	comma
	colon
	nullWord
	trueWord
	falseWord
	stringLiteral
	numberLiteral
	lineComment
	blockComment
	lineBreak
	space
	end
)

func (k kind) isComment() bool { return k == lineComment || k == blockComment }

type token struct {
	kind       kind
	start, end int
	bad        bool // unterminated, or holds an invalid escape or number
}

type scanner struct {
	text string
	at   int
}

var punctuation = map[byte]kind{'{': openBrace, '}': closeBrace, '[': openBracket, ']': closeBracket, ',': comma, ':': colon}

func (s *scanner) next() token {
	t := token{start: s.at}
	if s.at >= len(s.text) {
		t.kind, t.end = end, s.at
		return t
	}
	c := s.text[s.at]
	switch {
	case c == ' ' || c == '\t':
		t.kind = space
		for s.at < len(s.text) && (s.text[s.at] == ' ' || s.text[s.at] == '\t') {
			s.at++
		}
	case isEOL(c):
		t.kind = lineBreak
		s.at++
		if c == '\r' && s.at < len(s.text) && s.text[s.at] == '\n' {
			s.at++
		}
	case punctuation[c] != unknown:
		t.kind = punctuation[c]
		s.at++
	case c == '"':
		t.kind = stringLiteral
		t.bad = !s.scanString()
	case strings.HasPrefix(s.text[s.at:], "//"):
		t.kind = lineComment
		for s.at < len(s.text) && !isEOL(s.text[s.at]) {
			s.at++
		}
	case strings.HasPrefix(s.text[s.at:], "/*"):
		t.kind = blockComment
		if close := strings.Index(s.text[s.at+2:], "*/"); close >= 0 {
			s.at += close + 4
		} else {
			s.at, t.bad = len(s.text), true
		}
	case c == '-' || isDigit(c):
		t.kind = numberLiteral
		if !s.scanNumber() {
			t.bad = true
		}
	default:
		s.at++
		for s.at < len(s.text) && !strings.ContainsRune(" \t\r\n{}[]\":,/", rune(s.text[s.at])) {
			s.at++
		}
		switch s.text[t.start:s.at] {
		case "null":
			t.kind = nullWord
		case "true":
			t.kind = trueWord
		case "false":
			t.kind = falseWord
		}
	}
	t.end = s.at
	return t
}

func (s *scanner) scanString() bool {
	ok := true
	for s.at++; s.at < len(s.text); s.at++ {
		switch c := s.text[s.at]; {
		case c == '"':
			s.at++
			return ok
		case isEOL(c):
			return false
		case c < 0x20:
			ok = false
		case c == '\\':
			s.at++
			if s.at >= len(s.text) {
				return false
			}
			if s.text[s.at] == 'u' {
				if s.at+4 >= len(s.text) || !isHex(s.text[s.at+1:s.at+5]) {
					ok = false
				} else {
					s.at += 4
				}
			} else if !strings.ContainsRune(`"\/bfnrt`, rune(s.text[s.at])) {
				ok = false
			}
		}
	}
	return false
}

func (s *scanner) scanNumber() bool {
	digits := func() bool {
		start := s.at
		for s.at < len(s.text) && isDigit(s.text[s.at]) {
			s.at++
		}
		return s.at > start
	}
	has := func(set string) bool { return s.at < len(s.text) && strings.IndexByte(set, s.text[s.at]) >= 0 }
	if has("-") {
		s.at++
	}
	if has("0") {
		s.at++
	} else if !digits() {
		return false
	}
	if has(".") {
		s.at++
		if !digits() {
			return false
		}
	}
	if has("eE") {
		s.at++
		if has("+-") {
			s.at++
		}
		return digits()
	}
	return true
}

func isEOL(c byte) bool   { return c == '\n' || c == '\r' }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isHex(text string) bool {
	return strings.Trim(text, "0123456789abcdefABCDEF") == ""
}
