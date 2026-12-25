package main

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type tok_kind int

const (
	t_eof tok_kind = iota
	t_newline
	t_indent
	t_dedent
	t_name
	t_keyword
	t_int
	t_float
	t_text
	t_op
)

type token struct {
	kind  tok_kind
	text  string
	line  int
	num   int64
	float float64
	parts []raw_part
}

// raw_part is a piece of a text: either plain characters or the code between { and }.
type raw_part struct {
	text string
	code string
	line int
	hole bool
}

var keywords = map[string]bool{
	"fn": true, "return": true, "if": true, "else": true, "for": true,
	"in": true, "break": true, "continue": true, "and": true, "or": true, "not": true,
}

var operators = []string{
	"...", "**=", "//=", "<<=", ">>=", "<<", ">>", "&&", "||", "&=", "|=", "^=", "..", "**", "//", "==", "!=", "<=", ">=", "+=", "-=", "*=", "/=", "%=", "&&", "||", "++", "--", "->",
	"+", "-", "*", "/", "%", "=", "<", ">", "(", ")", "[", "]", "{", "}", ",", ":", ".", "!", ";", "?", "&", "|", "@", "^", "~", "$", "\\", "`",
}

type opener struct {
	char string
	line int
}

type lexer struct {
	src     string
	pos     int
	line    int
	toks    []token
	indents []int
	style   byte
	open    []opener
}

func lex(src string, line int, inline bool) []token {
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	l := &lexer{src: src, line: line, indents: []int{0}}
	fresh := !inline
	for {
		if fresh && len(l.open) == 0 {
			l.indentation()
			fresh = false
		}
		if l.pos >= len(l.src) {
			break
		}
		c := l.src[l.pos]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			l.pos++
		case c == '#':
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.pos++
			}
		case c == '\n':
			if len(l.open) == 0 && !l.goes_on() {
				l.newline()
				fresh = true
			}
			l.pos++
			l.line++
		case c == '"' || c == '\'':
			l.text(c)
		case c >= '0' && c <= '9':
			l.number()
		default:
			r, size := utf8.DecodeRuneInString(l.src[l.pos:])
			if r == '_' || unicode.IsLetter(r) {
				l.name()
			} else if r == '“' || r == '”' || r == '‘' || r == '’' {
				fail(l.line, "curly-quote")
			} else {
				l.operator(size)
			}
		}
	}
	if len(l.open) > 0 {
		o := l.open[len(l.open)-1]
		fail(o.line, "never-closed", o.char, closer(o.char))
	}
	l.newline()
	for len(l.indents) > 1 {
		l.indents = l.indents[:len(l.indents)-1]
		l.add(token{kind: t_dedent})
	}
	l.add(token{kind: t_eof})
	return l.toks
}

func closer(open string) string {
	return map[string]string{"(": ")", "[": "]", "{": "}"}[open]
}

func (l *lexer) add(t token) {
	if t.line == 0 {
		t.line = l.line
	}
	l.toks = append(l.toks, t)
}

func (l *lexer) newline() {
	if n := len(l.toks); n > 0 && l.toks[n-1].kind != t_newline && l.toks[n-1].kind != t_indent && l.toks[n-1].kind != t_dedent {
		l.add(token{kind: t_newline})
	}
}

// goes_on is true when the next line with code starts with .name, like a long chain does.
// Such a line could never stand alone, so it always belongs to the one above.
func (l *lexer) goes_on() bool {
	line, rest, more := "", l.src[l.pos+1:], true
	for more {
		line, rest, more = strings.Cut(rest, "\n")
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		r, _ := utf8.DecodeRuneInString(line[1:])
		return line[0] == '.' && (r == '_' || unicode.IsLetter(r))
	}
	return false
}

// indentation measures the spaces at the start of a line and opens or closes blocks.
func (l *lexer) indentation() {
	for {
		start := l.pos
		for l.pos < len(l.src) && (l.src[l.pos] == ' ' || l.src[l.pos] == '\t') {
			l.pos++
		}
		if l.pos >= len(l.src) {
			return
		}
		if l.src[l.pos] == '\n' {
			l.pos++
			l.line++
			continue
		}
		if l.src[l.pos] == '#' {
			for l.pos < len(l.src) && l.src[l.pos] != '\n' {
				l.pos++
			}
			continue
		}
		space := l.src[start:l.pos]
		for i := 0; i < len(space); i++ {
			if l.style == 0 {
				l.style = space[i]
			}
			if space[i] != l.style {
				fail(l.line, "mixed-indent")
			}
		}
		width, top := len(space), l.indents[len(l.indents)-1]
		if width > top {
			l.indents = append(l.indents, width)
			l.add(token{kind: t_indent})
			return
		}
		for width < l.indents[len(l.indents)-1] {
			l.indents = l.indents[:len(l.indents)-1]
			l.add(token{kind: t_dedent})
		}
		if width != l.indents[len(l.indents)-1] {
			fail(l.line, "bad-dedent")
		}
		return
	}
}

func (l *lexer) name() {
	start := l.pos
	for l.pos < len(l.src) {
		r, size := utf8.DecodeRuneInString(l.src[l.pos:])
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			break
		}
		l.pos += size
	}
	word := l.src[start:l.pos]
	if word == "r" && l.pos < len(l.src) && (l.src[l.pos] == '"' || l.src[l.pos] == '\'') {
		l.raw_text(l.src[l.pos])
		return
	}
	kind := t_name
	if keywords[word] {
		kind = t_keyword
	}
	l.add(token{kind: kind, text: word})
}

func (l *lexer) number() {
	start := l.pos
	rest := l.src[l.pos:]
	if len(rest) > 2 && rest[0] == '0' && (rest[1] == 'x' || rest[1] == 'b') {
		l.pos += 2
		for l.pos < len(l.src) && (is_word(l.src[l.pos])) {
			l.pos++
		}
		n, err := strconv.ParseInt(l.src[start:l.pos], 0, 64)
		if err != nil {
			fail(l.line, "bad-number", l.src[start:l.pos])
		}
		l.add(token{kind: t_int, text: l.src[start:l.pos], num: n})
		return
	}
	digits := func() {
		for l.pos < len(l.src) && (l.src[l.pos] >= '0' && l.src[l.pos] <= '9' || l.src[l.pos] == '_') {
			l.pos++
		}
	}
	digits()
	is_float := false
	if l.pos+1 < len(l.src) && l.src[l.pos] == '.' && l.src[l.pos+1] >= '0' && l.src[l.pos+1] <= '9' {
		is_float = true
		l.pos++
		digits()
	}
	if l.pos < len(l.src) && (l.src[l.pos] == 'e' || l.src[l.pos] == 'E') {
		save := l.pos
		l.pos++
		if l.pos < len(l.src) && (l.src[l.pos] == '+' || l.src[l.pos] == '-') {
			l.pos++
		}
		if l.pos < len(l.src) && l.src[l.pos] >= '0' && l.src[l.pos] <= '9' {
			is_float = true
			digits()
		} else {
			l.pos = save
		}
	}
	if l.pos < len(l.src) && is_word(l.src[l.pos]) {
		for l.pos < len(l.src) && is_word(l.src[l.pos]) {
			l.pos++
		}
		fail(l.line, "bad-number", l.src[start:l.pos])
	}
	word := l.src[start:l.pos]
	clean := strings.ReplaceAll(word, "_", "")
	if is_float {
		f, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			fail(l.line, "bad-number", word)
		}
		l.add(token{kind: t_float, text: word, float: f})
		return
	}
	n, err := strconv.ParseInt(clean, 10, 64)
	if err != nil {
		fail(l.line, "huge-number", word)
	}
	l.add(token{kind: t_int, text: word, num: n})
}

func is_word(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func (l *lexer) operator(size int) {
	rest := l.src[l.pos:]
	for _, op := range operators {
		if !strings.HasPrefix(rest, op) {
			continue
		}
		switch op {
		case "(", "[", "{":
			l.open = append(l.open, opener{op, l.line})
		case ")", "]", "}":
			if len(l.open) == 0 {
				fail(l.line, "never-opened", op)
			}
			o := l.open[len(l.open)-1]
			if closer(o.char) != op {
				fail(l.line, "wrong-close", o.char, o.line, closer(o.char), op)
			}
			l.open = l.open[:len(l.open)-1]
		}
		l.add(token{kind: t_op, text: op})
		l.pos += len(op)
		return
	}
	fail(l.line, "strange-char", rest[:size])
}

// raw_text reads r"...", where \ and { mean nothing special. Made for patterns and Windows paths.
func (l *lexer) raw_text(quote byte) {
	first := l.line
	mark := string(quote)
	if strings.HasPrefix(l.src[l.pos:], strings.Repeat(mark, 3)) {
		mark = strings.Repeat(mark, 3)
	}
	l.pos += len(mark)
	size := strings.Index(l.src[l.pos:], mark)
	if size < 0 || len(mark) == 1 && strings.Contains(l.src[l.pos:l.pos+size], "\n") {
		fail(first, "text-never-ends", mark)
	}
	inside := l.src[l.pos : l.pos+size]
	l.pos += size + len(mark)
	l.line += strings.Count(inside, "\n")
	t := token{kind: t_text, text: "r\"...\"", line: first, num: 1}
	if inside != "" {
		t.parts = []raw_part{{text: inside}}
	}
	l.add(t)
}

func (l *lexer) text(quote byte) {
	first := l.line
	triple := strings.HasPrefix(l.src[l.pos:], strings.Repeat(string(quote), 3))
	l.pos++
	if triple {
		l.pos += 2
		if l.pos < len(l.src) && l.src[l.pos] == '\n' {
			l.pos++
			l.line++
		}
	}
	var parts []raw_part
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			parts = append(parts, raw_part{text: b.String()})
			b.Reset()
		}
	}
	for {
		if l.pos >= len(l.src) || (!triple && l.src[l.pos] == '\n') {
			fail(first, "text-never-ends", string(quote))
		}
		c := l.src[l.pos]
		if c == quote {
			if !triple {
				l.pos++
				break
			}
			if strings.HasPrefix(l.src[l.pos:], strings.Repeat(string(quote), 3)) {
				l.pos += 3
				break
			}
		}
		switch c {
		case '\\':
			if l.pos+1 >= len(l.src) {
				fail(first, "text-never-ends", string(quote))
			}
			l.pos++
			e := l.src[l.pos]
			known := map[byte]string{'n': "\n", 't': "\t", 'r': "\r", '\\': "\\", '"': "\"", '\'': "'", '{': "{", '}': "}", '0': "\x00", 'e': "\x1b"}
			s, ok := known[e]
			if !ok {
				fail(l.line, "bad-escape", string(rune(e)))
			}
			b.WriteString(s)
			l.pos++
		case '{':
			if strings.HasPrefix(l.src[l.pos:], "{{") {
				b.WriteByte('{')
				l.pos += 2
				continue
			}
			flush()
			parts = append(parts, l.hole(first))
		case '}':
			if strings.HasPrefix(l.src[l.pos:], "}}") {
				l.pos++
			}
			b.WriteByte('}')
			l.pos++
		case '\n':
			l.line++
			fallthrough
		default:
			b.WriteByte(c)
			l.pos++
		}
	}
	flush()
	l.add(token{kind: t_text, text: "\"...\"", line: first, parts: parts})
}

// hole reads the code between { and } inside a text. The code may hold texts of its own.
func (l *lexer) hole(first int) raw_part {
	start, line, depth := l.pos+1, l.line, 0
	var quote byte
	for ; l.pos < len(l.src); l.pos++ {
		c := l.src[l.pos]
		if c == '\n' {
			break
		}
		if quote != 0 {
			if c == '\\' {
				l.pos++
			} else if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				code := l.src[start:l.pos]
				l.pos++
				if strings.TrimSpace(code) == "" {
					fail(line, "empty-hole")
				}
				return raw_part{code: code, line: line, hole: true}
			}
		}
	}
	fail(first, "hole-never-closed")
	return raw_part{}
}
