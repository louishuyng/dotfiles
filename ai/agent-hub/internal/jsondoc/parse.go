package jsondoc

import (
	"encoding/json"
	"errors"
	"strconv"
)

var (
	errSyntax = errors.New("invalid JSON syntax")
	errObject = errors.New("Expected a valid JSON object (comments and trailing commas are allowed).")
)

// node keeps where a value sits in the text, so an edit can replace only that part.
type node struct {
	start, end int
	value      any
	members    []member
}

type member struct {
	key   string
	start int
	node  *node
}

type parser struct {
	scanner
	token   token
	relaxed bool
	depth   int
}

// Parse reads strict JSON.
func Parse(text string) (any, error) {
	root, err := parseTree(text, false)
	if err != nil {
		return nil, err
	}
	return root.value, nil
}

// ParseObject reads a JSON object that may hold comments and trailing commas.
func ParseObject(text string) (*Object, error) {
	root, err := parseTree(text, true)
	if err != nil {
		return nil, errObject
	}
	object, ok := root.value.(*Object)
	if !ok {
		return nil, errObject
	}
	return object, nil
}

func parseTree(text string, relaxed bool) (*node, error) {
	p := &parser{scanner: scanner{text: text}, relaxed: relaxed}
	if err := p.advance(); err != nil {
		return nil, err
	}
	root, err := p.value()
	if err != nil {
		return nil, err
	}
	if p.token.kind != end {
		return nil, errSyntax
	}
	return root, nil
}

// advance moves to the next token that is not white space or an allowed comment.
func (p *parser) advance() error {
	for {
		p.token = p.next()
		switch {
		case p.token.bad || p.token.kind == unknown:
			return errSyntax
		case p.token.kind == space || p.token.kind == lineBreak:
		case p.token.kind.isComment():
			if !p.relaxed {
				return errSyntax
			}
		default:
			return nil
		}
	}
}

func (p *parser) value() (*node, error) {
	t := p.token
	n := &node{start: t.start, end: t.end}
	switch t.kind {
	case openBrace, openBracket:
		p.depth++
		defer func() { p.depth-- }()
		if p.depth > 1000 {
			return nil, errSyntax
		}
		var err error
		if t.kind == openBrace {
			err = p.object(n)
		} else {
			err = p.array(n)
		}
		if err != nil {
			return nil, err
		}
		n.end = p.token.end
	case stringLiteral:
		text, err := p.text(t)
		if err != nil {
			return nil, err
		}
		n.value = text
	case numberLiteral:
		number, err := strconv.ParseFloat(p.scanner.text[t.start:t.end], 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return nil, errSyntax
		}
		n.value = number
	case trueWord, falseWord:
		n.value = t.kind == trueWord
	case nullWord:
	default:
		return nil, errSyntax
	}
	return n, p.advance()
}

func (p *parser) text(t token) (string, error) {
	var text string
	if err := json.Unmarshal([]byte(p.scanner.text[t.start:t.end]), &text); err != nil {
		return "", errSyntax
	}
	return text, nil
}

func (p *parser) object(n *node) error {
	object := NewObject()
	n.value = object
	if err := p.advance(); err != nil {
		return err
	}
	for p.token.kind != closeBrace {
		if p.token.kind != stringLiteral {
			return errSyntax
		}
		start := p.token.start
		key, err := p.text(p.token)
		if err != nil {
			return err
		}
		if err := p.advance(); err != nil {
			return err
		}
		if p.token.kind != colon {
			return errSyntax
		}
		if err := p.advance(); err != nil {
			return err
		}
		child, err := p.value()
		if err != nil {
			return err
		}
		object.Set(key, child.value)
		n.members = append(n.members, member{key, start, child})
		if err := p.separator(closeBrace); err != nil {
			return err
		}
	}
	return nil
}

func (p *parser) array(n *node) error {
	items := []any{}
	if err := p.advance(); err != nil {
		return err
	}
	for p.token.kind != closeBracket {
		child, err := p.value()
		if err != nil {
			return err
		}
		items = append(items, child.value)
		if err := p.separator(closeBracket); err != nil {
			return err
		}
	}
	n.value = items
	return nil
}

func (p *parser) separator(close kind) error {
	if p.token.kind == close {
		return nil
	}
	if p.token.kind != comma {
		return errSyntax
	}
	if err := p.advance(); err != nil {
		return err
	}
	if p.token.kind == close && !p.relaxed {
		return errSyntax
	}
	return nil
}
