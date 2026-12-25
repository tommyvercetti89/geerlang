package main

import (
	"strconv"
	"strings"
)

type parser struct {
	toks    []token
	pos     int
	prog    *program
	in_fn   bool
	in_loop int
	depth   int
}

func parse(src string) *program {
	p := &parser{toks: lex(src, 1, false), prog: &program{fns: map[string]*fn_decl{}}}
	for p.peek().kind != t_eof {
		if p.is("fn") {
			p.function()
			continue
		}
		p.prog.body = append(p.prog.body, p.statement()...)
	}
	return p.prog
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) after() token {
	if p.pos+1 < len(p.toks) {
		return p.toks[p.pos+1]
	}
	return p.toks[p.pos]
}

func (p *parser) next() token {
	t := p.toks[p.pos]
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}

func (p *parser) is(text string) bool {
	t := p.peek()
	return (t.kind == t_op || t.kind == t_keyword) && t.text == text
}

func (p *parser) take(text string) bool {
	if p.is(text) {
		p.next()
		return true
	}
	return false
}

func (p *parser) want(text string) {
	if !p.take(text) {
		p.surprised()
	}
}

// surprised reports a token that makes no sense where it stands.
func (p *parser) surprised() {
	t := p.peek()
	switch t.kind {
	case t_newline, t_eof:
		line := t.line
		fail(line, "ends-early")
	case t_indent:
		fail(t.line, "odd-indent")
	case t_dedent:
		fail(t.line, "ends-early")
	}
	if hint, ok := foreign_ops[t.text]; ok && t.kind == t_op {
		fail(t.line, "foreign", t.text, hint)
	}
	if t.kind == t_op && t.text == "=" {
		fail(t.line, "single-equals")
	}
	fail(t.line, "surprise", t.text)
}

var foreign_ops = map[string]string{
	"&&": "and", "||": "or", "!": "not", "++": "x += 1", "--": "x -= 1",
}

// foreign words come from other languages and have another name here.
var foreign = map[string]string{
	"while": "for", "def": "fn", "func": "fn", "function": "fn", "elif": "else if", "elseif": "else if",
	"foreach": "for", "loop": "for", "switch": "if / else if", "match": "if / else if",
}

// needless words exist elsewhere, but Geer works without them.
var needless = map[string]string{
	"import": "no-import", "from": "no-import", "use": "no-import", "var": "no-var", "let": "no-var", "const": "no-var",
	"class": "no-class", "struct": "no-class", "pass": "no-pass", "try": "no-try", "except": "no-try", "catch": "no-try",
	"global": "no-global", "del": "no-del",
}

func (p *parser) foreign_word() {
	t, n := p.peek(), p.after()
	if t.kind != t_name {
		return
	}
	starts := n.kind == t_name || n.kind == t_int || n.kind == t_float || n.kind == t_text || n.kind == t_newline ||
		n.kind == t_keyword && n.text == "not" || n.kind == t_op && n.text == ":"
	if hint, ok := foreign[t.text]; ok && (starts || n.text == "(" && p.line_ends_with_colon()) {
		fail(t.line, "foreign", t.text, hint)
	}
	if code, ok := needless[t.text]; ok && starts {
		fail(t.line, code, t.text)
	}
	if t.text == "print" && (n.kind == t_text || n.kind == t_name || n.kind == t_int || n.kind == t_float) {
		fail(t.line, "print-parens")
	}
}

// explain_range answers range(...) from Python with the same range the way Geer writes it.
func explain_range(line int, args []expr) {
	if len(args) == 1 {
		if s := range_text(args[0]); strings.Contains(s, "..") {
			fail(line, "range-spare", s, s)
		}
	}
	from, to := "0", ""
	switch len(args) {
	case 1:
		to = one_less(args[0])
	case 2:
		from, to = range_text(args[0]), one_less(args[1])
	}
	if from == "" || to == "" {
		fail(line, "no-range")
	}
	old := range_text(args[0])
	if len(args) == 2 {
		old += ", " + range_text(args[1])
	}
	fail(line, "range-python", old, from+".."+to)
}

// one_less writes the last number that Python would reach, because its end doesn't count.
func one_less(x expr) string {
	if n, ok := x.(*int_lit); ok {
		if n.value < 1 {
			return "" // an empty or backward range, better no advice than a strange one
		}
		return strconv.FormatInt(n.value-1, 10)
	}
	if s := range_text(x); s != "" && !strings.Contains(s, "..") {
		return s + " - 1"
	}
	return ""
}

// range_text writes a short expression the way the user did, or gives "" for longer ones.
func range_text(x expr) string {
	switch x := x.(type) {
	case *int_lit:
		return strconv.FormatInt(x.value, 10)
	case *name_expr:
		return x.name
	case *field_expr:
		if s := range_text(x.x); s != "" {
			return s + "." + x.name
		}
	case *call_expr:
		if s := range_text(x.callee); s != "" && len(x.args) == 0 {
			return s + "()"
		} else if s != "" && len(x.args) == 1 {
			if a := range_text(x.args[0]); a != "" {
				return s + "(" + a + ")"
			}
		}
	case *range_expr:
		if from, to := range_text(x.from), range_text(x.to); from != "" && to != "" {
			return from + ".." + to
		}
	}
	return ""
}

func (p *parser) line_ends_with_colon() bool {
	for i := p.pos; i < len(p.toks); i++ {
		if p.toks[i].kind == t_newline {
			return p.toks[i-1].text == ":"
		}
	}
	return false
}

func (p *parser) function() {
	line := p.next().line
	t := p.next()
	if t.kind != t_name {
		p.pos--
		p.surprised()
	}
	f := &fn_decl{spot: spot{line}, name: t.text, locals: map[string]bool{}}
	if old := p.prog.fns[f.name]; old != nil {
		fail(line, "fn-twice", f.name, old.line)
	}
	p.want("(")
	for !p.is(")") {
		a := p.next()
		if a.kind != t_name {
			p.pos--
			p.surprised()
		}
		for _, old := range f.params {
			if old == a.text {
				fail(a.line, "param-twice", a.text)
			}
		}
		f.params = append(f.params, a.text)
		if p.take("=") {
			value := p.expression()
			if !is_literal(value) {
				fail(a.line, "default-literal", a.text)
			}
			f.defaults = append(f.defaults, value)
		} else {
			if n := len(f.defaults); n > 0 && f.defaults[n-1] != nil {
				fail(a.line, "default-order", a.text)
			}
			f.defaults = append(f.defaults, nil)
		}
		if !p.take(",") {
			break
		}
	}
	p.want(")")
	p.in_fn = true
	f.body = p.block("fn")
	p.in_fn = false
	collect_names(f.body, f.locals)
	p.prog.fns[f.name] = f
	p.prog.order = append(p.prog.order, f)
}

func collect_names(body []stmt, names map[string]bool) {
	for _, s := range body {
		switch s := s.(type) {
		case *assign_stmt:
			if n, ok := s.target.(*name_expr); ok {
				names[n.name] = true
			}
		case *for_stmt:
			for _, n := range s.names {
				names[n] = true
			}
			collect_names(s.body, names)
		case *if_stmt:
			for _, b := range s.blocks {
				collect_names(b, names)
			}
			collect_names(s.other, names)
		}
	}
}

func (p *parser) block(what string) []stmt {
	if !p.is(":") {
		if t := p.peek(); t.kind == t_newline || t.kind == t_eof {
			fail(t.line, "missing-colon", what)
		}
		if p.is("{") {
			fail(p.peek().line, "no-braces")
		}
		p.surprised()
	}
	line := p.next().line
	if p.peek().kind != t_newline {
		return p.statement()
	}
	p.next()
	if p.peek().kind != t_indent {
		fail(line, "empty-block", what)
	}
	p.next()
	var body []stmt
	for p.peek().kind != t_dedent && p.peek().kind != t_eof {
		body = append(body, p.statement()...)
	}
	if p.peek().kind == t_dedent {
		p.next()
	}
	return body
}

func (p *parser) end_line() {
	t := p.peek()
	if t.kind == t_op && t.text == ";" {
		fail(t.line, "no-semicolon")
	}
	if t.kind != t_newline && t.kind != t_eof {
		p.surprised()
	}
	if t.kind == t_newline {
		p.next()
	}
}

func (p *parser) statement() []stmt {
	p.foreign_word()
	t := p.peek()
	here := spot{t.line}
	if t.kind == t_indent {
		fail(t.line, "odd-indent")
	}
	if t.kind == t_keyword {
		switch t.text {
		case "fn":
			fail(t.line, "nested-fn")
		case "else":
			fail(t.line, "lonely-else")
		case "if":
			return []stmt{p.if_block()}
		case "for":
			return []stmt{p.for_block()}
		case "break", "continue":
			if p.in_loop == 0 {
				fail(t.line, "loop-only", t.text)
			}
			p.next()
			p.end_line()
			if t.text == "continue" {
				return []stmt{&continue_stmt{here}}
			}
			return []stmt{&break_stmt{here}}
		case "return":
			if !p.in_fn {
				fail(t.line, "return-outside")
			}
			p.next()
			r := &return_stmt{spot: here}
			if k := p.peek().kind; k != t_newline && k != t_eof {
				r.value = p.expression()
			}
			p.end_line()
			return []stmt{r}
		}
	}
	x := p.expression()
	o := p.peek()
	if o.kind == t_op {
		aug := strings.TrimSuffix(o.text, "=")
		switch {
		case o.text == "=":
			p.next()
			p.assignable(x)
			value := p.expression()
			if p.is("=") {
				fail(t.line, "chain-assign")
			}
			p.end_line()
			return []stmt{&assign_stmt{spot: here, target: x, value: value}}
		case len(aug) > 0 && len(aug) < len(o.text) && strings.Contains(" + - * / % ** // & | ^ << >> ", " "+aug+" "):
			p.next()
			p.assignable(x)
			value := &binary{spot: here, op: aug, l: x, r: p.expression()}
			p.end_line()
			return []stmt{&assign_stmt{spot: here, target: x, value: value, aug: true}}
		case o.text == ",":
			fail(o.line, "many-assign")
		}
	}
	p.end_line()
	return []stmt{&expr_stmt{here, x}}
}

func (p *parser) assignable(x expr) {
	switch x := x.(type) {
	case *name_expr, *field_expr:
		return
	case *index_expr:
		if _, ok := x.i.(*range_expr); !ok {
			return
		}
	}
	fail(x.at(), "cant-assign")
}

func (p *parser) if_block() stmt {
	s := &if_stmt{spot: spot{p.next().line}}
	s.conds = append(s.conds, p.expression())
	s.blocks = append(s.blocks, p.block("if"))
	for {
		if t := p.peek(); t.kind == t_name && t.text == "elif" {
			fail(t.line, "foreign", "elif", "else if")
		}
		if !p.is("else") {
			return s
		}
		p.next()
		if p.take("if") {
			s.conds = append(s.conds, p.expression())
			s.blocks = append(s.blocks, p.block("else if"))
			continue
		}
		s.other = p.block("else")
		return s
	}
}

func (p *parser) for_block() stmt {
	s := &for_stmt{spot: spot{p.next().line}}
	first, second := p.peek(), p.after()
	if first.kind == t_name && (second.text == "in" && second.kind == t_keyword || second.text == "," && second.kind == t_op) {
		s.names = append(s.names, p.next().text)
		if p.take(",") {
			t := p.next()
			if t.kind != t_name {
				p.pos--
				p.surprised()
			}
			s.names = append(s.names, t.text)
			if t.text == s.names[0] {
				fail(t.line, "param-twice", t.text)
			}
		}
		p.want("in")
		s.over = p.expression()
	} else if !p.is(":") {
		s.cond = p.expression()
	}
	p.in_loop++
	s.body = p.block("for")
	p.in_loop--
	return s
}

func (p *parser) expression() expr {
	p.depth++
	if p.depth > 500 {
		fail(p.peek().line, "too-nested")
	}
	x := p.or_expr()
	p.depth--
	return x
}

func (p *parser) or_expr() expr {
	x := p.and_expr()
	for p.is("or") {
		line := p.next().line
		x = &binary{spot{line}, "or", x, p.and_expr()}
	}
	return x
}

func (p *parser) and_expr() expr {
	x := p.not_expr()
	for p.is("and") {
		line := p.next().line
		x = &binary{spot{line}, "and", x, p.not_expr()}
	}
	return x
}

func (p *parser) not_expr() expr {
	if p.is("not") {
		line := p.next().line
		return &unary{spot{line}, "not", p.not_expr()}
	}
	return p.compare_expr()
}

func (p *parser) compare_expr() expr {
	x := p.range_level()
	var c *compare
	for {
		t := p.peek()
		op := ""
		if t.kind == t_op && strings.Contains(" == != < <= > >= ", " "+t.text+" ") {
			op = t.text
		} else if p.is("in") {
			op = "in"
		} else if p.is("not") && p.after().kind == t_keyword && p.after().text == "in" {
			p.next()
			op = "not in"
		}
		if op == "" {
			if c == nil {
				return x
			}
			return c
		}
		p.next()
		if c == nil {
			c = &compare{spot: spot{t.line}, xs: []expr{x}}
		}
		c.ops = append(c.ops, op)
		c.xs = append(c.xs, p.range_level())
	}
}

func (p *parser) range_level() expr {
	x := p.bits(0)
	if p.is("..") {
		line := p.next().line
		return &range_expr{spot{line}, x, p.bits(0)}
	}
	return x
}

var bit_levels = [][]string{{"|"}, {"^"}, {"&"}, {"<<", ">>"}}

func (p *parser) bits(level int) expr {
	if level == len(bit_levels) {
		return p.sum()
	}
	x := p.bits(level + 1)
	for {
		found := false
		for _, op := range bit_levels[level] {
			if p.is(op) {
				line := p.next().line
				x = &binary{spot{line}, op, x, p.bits(level + 1)}
				found = true
			}
		}
		if !found {
			return x
		}
	}
}

func (p *parser) sum() expr {
	x := p.product()
	for p.is("+") || p.is("-") {
		t := p.next()
		x = &binary{spot{t.line}, t.text, x, p.product()}
	}
	return x
}

func (p *parser) product() expr {
	x := p.minus()
	for p.is("*") || p.is("/") || p.is("//") || p.is("%") {
		t := p.next()
		x = &binary{spot{t.line}, t.text, x, p.minus()}
	}
	return x
}

func (p *parser) minus() expr {
	if p.is("-") {
		line := p.next().line
		x := p.minus()
		switch n := x.(type) {
		case *int_lit:
			n.value = -n.value
			return n
		case *float_lit:
			n.value = -n.value
			return n
		}
		return &unary{spot{line}, "-", x}
	}
	if p.is("+") {
		p.next()
		return p.minus()
	}
	if p.is("~") {
		line := p.next().line
		return &unary{spot{line}, "~", p.minus()}
	}
	return p.power()
}

func (p *parser) power() expr {
	x := p.postfix()
	if p.is("**") {
		line := p.next().line
		return &binary{spot{line}, "**", x, p.minus()}
	}
	return x
}

func (p *parser) postfix() expr {
	x := p.atom()
	for {
		t := p.peek()
		switch {
		case p.is("("):
			p.next()
			c := &call_expr{spot: spot{t.line}, callee: x}
			for !p.is(")") {
				c.args = append(c.args, p.expression())
				if p.is("=") {
					fail(t.line, "named-arg")
				}
				if !p.take(",") {
					break
				}
			}
			p.want(")")
			x = c
		case p.is("["):
			p.next()
			i := p.expression()
			if p.is(":") {
				fail(t.line, "colon-slice")
			}
			p.want("]")
			x = &index_expr{spot{t.line}, x, i}
		case p.is("."):
			p.next()
			n := p.next()
			if n.kind != t_name && n.kind != t_keyword {
				p.pos--
				p.surprised()
			}
			x = &field_expr{spot{n.line}, x, n.text}
		default:
			return x
		}
	}
}

func (p *parser) atom() expr {
	t := p.peek()
	here := spot{t.line}
	switch t.kind {
	case t_int:
		p.next()
		return &int_lit{here, t.num}
	case t_float:
		p.next()
		return &float_lit{here, t.float}
	case t_text:
		p.next()
		if p.peek().kind == t_text {
			fail(t.line, "two-texts")
		}
		return p.text_value(t)
	case t_name:
		p.next()
		if t.text == "true" || t.text == "false" {
			return &bool_lit{here, t.text == "true"}
		}
		if t.text == "none" {
			return &none_lit{here}
		}
		if n := p.peek(); t.text == "range" && (n.kind == t_int || n.kind == t_name || n.kind == t_float) {
			explain_range(t.line, []expr{p.expression()}) // range 1..99
		}
		return &name_expr{here, t.text}
	case t_keyword:
		if t.text == "fn" {
			return p.lambda()
		}
		if t.text == "if" {
			fail(t.line, "inline-if")
		}
	case t_op:
		switch t.text {
		case "(":
			p.next()
			x := p.expression()
			if p.is(",") {
				fail(t.line, "no-tuple")
			}
			p.want(")")
			if n, ok := x.(*int_lit); ok { // so (-2) ** 2 is not read as -(2 ** 2)
				return &int_lit{n.spot, n.value}
			}
			return x
		case "[":
			p.next()
			l := &list_lit{spot: here}
			for !p.is("]") {
				l.items = append(l.items, p.expression())
				if p.is("for") {
					fail(t.line, "no-comprehension")
				}
				if !p.take(",") {
					break
				}
			}
			p.want("]")
			return l
		case "{":
			return p.braces()
		}
	}
	p.surprised()
	return nil
}

// lambda reads a function without a name. Its body is a single expression.
func (p *parser) lambda() expr {
	l := &lambda_lit{spot: spot{p.next().line}}
	p.want("(")
	for !p.is(")") {
		a := p.next()
		if a.kind != t_name {
			p.pos--
			p.surprised()
		}
		for _, old := range l.params {
			if old == a.text {
				fail(a.line, "param-twice", a.text)
			}
		}
		l.params = append(l.params, a.text)
		if !p.take(",") {
			break
		}
	}
	p.want(")")
	p.want(":")
	if k := p.peek().kind; k == t_newline || k == t_eof {
		fail(l.line, "lambda-line")
	}
	l.body = p.expression()
	return l
}

func is_literal(x expr) bool {
	all := func(xs []expr) bool {
		for _, x := range xs {
			if !is_literal(x) {
				return false
			}
		}
		return true
	}
	switch x := x.(type) {
	case *int_lit, *float_lit, *bool_lit, *none_lit:
		return true
	case *text_lit:
		for _, p := range x.parts {
			if p.x != nil {
				return false
			}
		}
		return true
	case *list_lit:
		return all(x.items)
	case *map_lit:
		return all(x.keys) && all(x.values)
	case *record_lit:
		return all(x.values)
	}
	return false
}

// copy_literal makes a fresh default value for one call, so calls never share a list.
func copy_literal(x expr) expr {
	each := func(xs []expr) []expr {
		out := make([]expr, len(xs))
		for i, x := range xs {
			out[i] = copy_literal(x)
		}
		return out
	}
	switch x := x.(type) {
	case *int_lit:
		c := *x
		return &c
	case *float_lit:
		c := *x
		return &c
	case *bool_lit:
		c := *x
		return &c
	case *none_lit:
		c := *x
		return &c
	case *text_lit:
		c := *x
		return &c
	case *list_lit:
		return &list_lit{x.spot, each(x.items)}
	case *map_lit:
		return &map_lit{x.spot, each(x.keys), each(x.values)}
	case *record_lit:
		return x // the same place in the program, so its fields may stretch
	}
	panic("not a literal")
}

// braces reads {name: value} as a record and {"key": value} as a map.
func (p *parser) braces() expr {
	here := spot{p.next().line}
	if p.peek().kind == t_name && p.after().text == ":" && p.after().kind == t_op {
		r := &record_lit{spot: here}
		for !p.is("}") {
			n := p.next()
			if n.kind != t_name {
				fail(n.line, "mixed-braces")
			}
			for _, old := range r.names {
				if old == n.text {
					fail(n.line, "field-twice", n.text)
				}
			}
			p.want(":")
			r.names = append(r.names, n.text)
			r.values = append(r.values, p.expression())
			if !p.take(",") {
				break
			}
		}
		p.want("}")
		return r
	}
	m := &map_lit{spot: here}
	for !p.is("}") {
		m.keys = append(m.keys, p.expression())
		p.want(":")
		m.values = append(m.values, p.expression())
		if !p.take(",") {
			break
		}
	}
	p.want("}")
	return m
}

func (p *parser) text_value(t token) expr {
	x := &text_lit{spot: spot{t.line}, raw: t.num == 1}
	for _, part := range t.parts {
		if !part.hole {
			x.parts = append(x.parts, text_part{text: part.text})
			continue
		}
		inner := &parser{toks: lex(part.code, part.line, true), prog: p.prog, in_fn: p.in_fn, depth: p.depth + 1}
		value := inner.expression()
		if k := inner.peek(); k.kind != t_newline && k.kind != t_eof {
			fail(part.line, "bad-hole", "{"+part.code+"}")
		}
		x.parts = append(x.parts, text_part{x: value})
	}
	return x
}
