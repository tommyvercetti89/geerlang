package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// This file checks go.package.Name, everything a program takes straight from Go.
// gocode.go writes the Go code for it.

// go_use is one use of something from Go: a call, a new value, a field or a plain name.
type go_use struct {
	item    *go_item // nil when a function kept in a name is called
	recv    expr     // the value in front of the dot
	form    *go_form // the type of the function or the value
	makes   bool     // a new value of a type: go.strings.Builder()
	names   []string // the fields a new value starts with
	args    []*go_arg
	spread  bool // the last argument is a list for ...T
	letters map[string]*typ
	results []go_input // without the error at the end
	failing bool       // there is an error at the end
	shape   string     // none, one, maybe, record
	fill    int        // this input is a count, and the call fills that many bytes; -1 for no
	fresh   bool       // the first input is left out, and the call writes its answer there
	copies  bool       // works on a copy of a list, which Go would change
}

type go_arg struct {
	x    expr
	form *go_form
	how  string // "" plain, nil, any, text, reader, rune, byte, error, count, func, direct
	want *typ
	back *version // a function of the program that Go calls
	call *typ     // what that function gets and gives
	item *go_item // a function of Go handed on: go.sha256.New
}

// ---- names ----

// go_path takes go.net.http.Get apart. It is nil when x is something else.
func (c *checker) go_path(x expr) []string {
	switch x := x.(type) {
	case *name_expr:
		if x.name == "go" && !c.has_variable("go") {
			return []string{}
		}
	case *field_expr:
		if path := c.go_path(x.x); path != nil {
			return append(path, x.name)
		}
	}
	return nil
}

func big_letter(name string) bool {
	r, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(r)
}

// go_item finds what a name like go.http.Get stands for. It is nil for everything that
// doesn't start with go, or goes on behind the name: go.os.Args.len
func (c *checker) go_item(x *field_expr) *go_item {
	path := c.go_path(x)
	if path == nil {
		return nil
	}
	for _, part := range path[:len(path)-1] {
		if big_letter(part) {
			return nil
		}
	}
	last := path[len(path)-1]
	if !big_letter(last) {
		if p := golib().find(path); p != nil {
			example := p.order[0]
			for _, name := range p.order {
				if p.items[name].kind == 'F' {
					example = name
					break
				}
			}
			fail(x.line, "go-package-value", "go."+p.short(), "go."+p.short()+"."+example)
		}
		if len(path) == 1 {
			c.unknown_package(x.line, path)
		}
	}
	p := golib().find(path[:len(path)-1])
	if p == nil {
		if !big_letter(last) { // go.net.htp may be a package or a name
			path = append(path, "")
		}
		c.unknown_package(x.line, path[:len(path)-1])
	}
	i := p.items[last]
	if i == nil {
		fail_near(x.line, "go."+p.short(), last, p.order)
	}
	if i.kind == 'A' { // os.FileInfo is fs.FileInfo
		if t := golib().find_type(i.text); t != nil {
			i = t
		}
	}
	c.go_since(i, x.line)
	return i
}

// go_since remembers the newest thing a program uses, for people who bring their own Go.
func (c *checker) go_since(i *go_item, line int) {
	if c.newest == nil || i.since > c.newest.since {
		c.newest = i
	}
}

// find takes a package by its whole path, or by its last name when only one has it.
func (l *go_library) find(path []string) *go_package {
	if p := l.packages[strings.Join(path, "/")]; p != nil {
		return p
	}
	if len(path) == 1 {
		if paths := l.short[path[0]]; len(paths) == 1 {
			return l.packages[paths[0]]
		}
	}
	return nil
}

func (c *checker) unknown_package(line int, path []string) {
	if len(path) == 0 { // go.Println
		fail(line, "go-no-package")
	}
	l := golib()
	name := strings.Join(path, ".")
	if paths := l.short[name]; len(paths) > 1 {
		names := []string{}
		for _, p := range paths {
			names = append(names, "go."+strings.ReplaceAll(p, "/", "."))
		}
		fail(line, "go-which", "go."+name, strings.Join(names, ", "))
	}
	best, distance := "", 2+len(name)/4
	try := func(shown, other string) {
		if d := edits(name, other); d < distance || d == distance && shown < best {
			best, distance = shown, d
		}
	}
	for path, p := range l.packages {
		try(p.short(), p.name)
		try(p.short(), strings.ReplaceAll(path, "/", "."))
	}
	if best != "" {
		fail(line, "go-package-near", "go."+name, "go."+best)
	}
	fail(line, "go-package", "go."+name)
}

// fail_near says that a name isn't there, and which one is meant when that is clear.
// to_upper and toupper both lead to ToUpper.
func fail_near(line int, home, name string, all []string) {
	flat := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "_", "")) }
	best, distance := "", 1+len(name)/3
	for _, other := range all {
		if flat(other) == flat(name) {
			fail(line, "go-name-near", home, name, home+"."+other)
		}
		if d := edits(name, other); d < distance {
			best, distance = other, d
		}
	}
	if best != "" {
		fail(line, "go-name-near", home, name, home+"."+best)
	}
	fail(line, "go-name", home, name, strings.TrimPrefix(home, "go."))
}

// ---- values ----

// go_name is a name without parentheses behind it: go.math.Pi, go.time.Second, go.os.Args.
func (c *checker) go_name(x *field_expr, i *go_item) *typ {
	if i.kind == 'F' || i.kind == 'T' {
		fail(x.line, "needs-parens", "go."+i.full())
	}
	u := &go_use{item: i, form: i.what(), fill: -1}
	t := geer_type(u.form, nil)
	if t == nil {
		c.go_refuse(x.line, i, "type")
	}
	if i.home.path == "os" {
		c.std_out = c.std_out || i.name == "Stdout" || i.name == "Stderr"
		c.std_in = c.std_in || i.name == "Stdin"
	}
	c.v.calls[x] = &call_info{native: u, result: t}
	return t
}

// go_member is a field or a method behind a Go value.
func (c *checker) go_member(line int, t *typ, name string) *go_item {
	owner := t.native.item()
	if owner == nil {
		fail(line, "field-on", t, name)
	}
	i := owner.members[name]
	if i == nil {
		if len(owner.order) == 0 {
			fail(line, "field-on", t, name)
		}
		fail_near(line, owner.full(), name, owner.order)
	}
	c.go_since(i, line)
	return i
}

func (c *checker) go_field(x *field_expr, t *typ) *typ {
	i := c.go_member(x.line, t, x.name)
	if i.kind == 'M' {
		fail(x.line, "needs-parens", x.name)
	}
	r := geer_type(i.what(), nil)
	if r == nil {
		c.go_refuse(x.line, i, "type")
	}
	c.v.calls[x] = &call_info{native: &go_use{item: i, recv: x.x, form: i.what(), fill: -1}, result: r}
	return r
}

// go_store is x.Timeout = 5 for a field of a Go value.
func (c *checker) go_store(s *assign_stmt, target *field_expr, t *typ) {
	i := c.go_member(s.line, t, target.name)
	if i.kind == 'M' {
		fail(s.line, "go-method-set", i.full())
	}
	if t.native.kind != f_pointer {
		fail(s.line, "go-value-set", t, target.name)
	}
	u := &go_use{item: i, form: i.what(), fill: -1}
	if geer_type(u.form, nil) == nil {
		c.go_refuse(s.line, i, "type")
	}
	a := c.go_take(s.line, u, i.full(), s.value, u.form)
	c.go_take_function(s.line, u, i.full(), a)
	u.args = []*go_arg{a}
	c.v.calls[target] = &call_info{native: u, result: none_t}
}

// go_refuse explains why something from Go has no way into Geer.
func (c *checker) go_refuse(line int, i *go_item, reason string) {
	fail(line, "go-no-"+reason, i.shown())
}

// ---- calls ----

func (c *checker) go_call(x *call_expr, i *go_item, recv expr) *typ {
	line := x.callee.at()
	if i.kind == 'T' {
		return c.go_make(x, i)
	}
	form := i.what()
	if i.kind == 'V' || i.kind == 'D' { // a function kept in a variable or a field
		if form.under().kind != f_func {
			fail(line, "no-parens", i.full())
		}
		form = form.under()
	}
	if i.kind == 'C' {
		fail(line, "no-parens", "go."+i.full())
	}
	return c.go_function(x, &go_use{item: i, recv: recv, form: form, fill: -1})
}

// go_function checks a call of a Go function and says what comes out of it in Geer.
func (c *checker) go_function(x *call_expr, u *go_use) *typ {
	line, name := x.callee.at(), "this"
	if u.item != nil {
		name = u.item.shown()
	}
	inputs, reason := u.plan()
	if reason != "" {
		c.go_refuse(line, u.item, reason)
	}
	fixed := len(inputs)
	if u.form.spread {
		fixed--
	}
	if len(x.args) < fixed || len(x.args) > fixed && !u.form.spread {
		fail(line, "builtin-count", name, go_usage(name, u))
	}
	for n, a := range x.args {
		form := inputs[min(n, len(inputs)-1)].form
		if u.form.spread && n == fixed && len(x.args) == len(inputs) && !form.is("any") && c.is_list(a, geer_type(form, u.letters)) {
			u.spread = true
			form = &go_form{kind: f_slice, elem: form, text: "[]" + form.text}
		}
		if n == u.fill {
			t := c.solid(a)
			if !c.fits(a, t, int_t) {
				fail(a.at(), "bad-arg", name, int_t, t)
			}
			u.args = append(u.args, &go_arg{x: a, form: form, how: "count", want: int_t})
			continue
		}
		u.args = append(u.args, c.go_take(a.at(), u, name, a, form))
	}
	for _, a := range u.args { // functions last, when what they receive is known
		c.go_take_function(a.x.at(), u, name, a)
	}
	for letter, t := range u.letters {
		if promise := u.promise(letter); promise == "o" {
			c.must(line, t, "o", "no-order")
		} else if promise == "k" {
			c.must(line, t, "k", "key-kind")
		}
	}
	c.v.calls[x] = &call_info{native: u, args: x.args, result: u.result()}
	return c.v.calls[x].result
}

// is_list looks at an argument of ...T: go.filepath.Join(parts) hands over the whole list.
func (c *checker) is_list(x expr, item *typ) bool {
	if _, ok := x.(*lambda_lit); ok {
		return false
	}
	if _, ok := x.(*none_lit); ok {
		return false
	}
	if f, ok := x.(*field_expr); ok {
		if i := c.go_item(f); i != nil && i.kind == 'F' {
			return false
		}
	}
	t := strip(c.value(x))
	return t.kind == k_list && (!is_kind(item, k_list) || is_kind(t.args[0], k_list))
}

func (u *go_use) promise(letter string) string {
	found := ""
	var look func(f *go_form)
	look = func(f *go_form) {
		if f == nil {
			return
		}
		if f.kind == f_letter && f.name == letter {
			found = f.text
		}
		look(f.elem)
		look(f.key)
		for _, in := range f.inputs {
			look(in.form)
		}
	}
	for _, in := range u.form.inputs {
		look(in.form)
	}
	return found
}

// plan decides how a Go function looks in Geer. It gives the inputs people write, or the
// reason why there is no way.
func (u *go_use) plan() (inputs []go_input, reason string) {
	i := u.item
	u.letters = map[string]*typ{}
	inputs, u.results = u.form.inputs, u.form.results
	if i != nil && strings.HasPrefix(i.flags, "x") {
		return nil, strings.TrimPrefix(i.flags, "x")
	}
	values := i != nil && i.home.path == "context" // ctx.Err() asks, it doesn't fail
	if n := len(u.results); n > 0 && u.results[n-1].form.is_error() && !values {
		u.results, u.failing = u.results[:n-1], true
	}
	if i != nil && i.writes != "" {
		if reason := u.plan_bytes(); reason != "" {
			return nil, reason
		}
		if u.fresh {
			inputs = inputs[1:]
		}
	}
	for n, in := range inputs {
		if in.form.is("any") || n == u.fill || in.form.under().kind == f_func { // functions are looked at one by one
			continue
		}
		if geer_type(in.form, u.letters) == nil {
			return nil, "type"
		}
	}
	list := ""
	for _, r := range u.results {
		if geer_type(r.form, u.letters) == nil {
			return nil, "type"
		}
		if r.form.kind == f_slice && r.form.elem.kind == f_letter {
			list = r.form.elem.name
		}
	}
	if list != "" { // Delete, Compact and friends write into their list and give back a part of it
		for _, in := range inputs {
			u.copies = u.copies || in.form.kind == f_slice && in.form.elem.kind == f_letter && in.form.elem.name == list
		}
	}
	switch n := len(u.results); {
	case n == 0 && !u.fresh:
		u.shape = "none"
	case n == 0 || n == 1:
		u.shape = "one"
	case n == 2 && u.results[1].form.is("bool") && u.comma_ok():
		u.shape = "maybe"
	default:
		u.shape = "record"
	}
	return inputs, ""
}

// comma_ok finds the second result that only says whether the first one is there.
func (u *go_use) comma_ok() bool {
	if u.fill >= 0 || u.item != nil && u.item.home.path == "slices" { // the place counts there too
		return false
	}
	name := u.results[1].name
	return name == "ok" || name == "found" || name == "_"
}

// plan_bytes finds a form for functions that write into the bytes they get. Bytes never
// change in Geer, so the answer has to come back as a value.
func (u *go_use) plan_bytes() (reason string) {
	inputs := u.form.inputs
	if len(u.results) == 1 && u.results[0].form.bytes_like() && u.results[0].form.kind == f_slice {
		return "" // Seal(dst, ...) gives the longer dst back
	}
	if u.item.home.path == "io" && u.item.name == "CopyBuffer" {
		return "" // only a place to work in
	}
	if strings.Contains(u.item.writes, " ") {
		return "bytes"
	}
	at := int(u.item.writes[0] - '0')
	if len(u.results) > 0 && u.results[0].form.is("int") && (strings.HasPrefix(u.item.name, "Read") || u.item.full() == "runtime.Stack") {
		u.fill = at // Read(p) becomes Read(count), and gives the bytes
		return ""
	}
	if at != 0 || inputs[0].name != "dst" || len(inputs) < 2 || strings.HasPrefix(u.item.name, "Encode") || strings.HasPrefix(u.item.name, "Decode") {
		return "bytes"
	}
	for _, in := range inputs[1:] {
		if in.form.kind != f_slice || !in.form.elem.is_byte() {
			return "bytes"
		}
	}
	if u.failing || len(u.results) > 1 {
		return "bytes"
	}
	u.fresh = true // Encrypt(dst, src) becomes Encrypt(src)
	return ""
}

var place_names = []string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth"}

// result is the type of a whole call in Geer.
func (u *go_use) result() *typ {
	of := func(n int) *typ {
		if n == 0 && u.fill >= 0 {
			return bytes_t
		}
		return geer_type(u.results[n].form, u.letters)
	}
	switch u.shape {
	case "none":
		return none_t
	case "one":
		if u.fresh {
			return bytes_t
		}
		return of(0)
	case "maybe":
		if t := of(0); t.kind == k_maybe {
			return t
		}
		return maybe_of(of(0))
	}
	t := &typ{kind: k_record}
	for n, r := range u.results {
		name := r.name
		if n == 0 && u.fill >= 0 {
			name = "data"
		}
		if name == "_" || t.field(name) >= 0 {
			name = place_names[n]
		}
		t.fields = append(t.fields, name)
		t.args = append(t.args, of(n))
	}
	return t
}

// go_take checks one argument against the Go type it goes into.
func (c *checker) go_take(line int, u *go_use, name string, x expr, form *go_form) *go_arg {
	a := &go_arg{x: x, form: form}
	if is_none(x) && form.can_be_nil() {
		c.v.types[x] = maybe_of(text_t)
		a.how = "nil"
		return a
	}
	if form.under().kind == f_func {
		if f, ok := x.(*field_expr); ok {
			if i := c.go_item(f); i != nil && i.kind == 'F' { // go.hmac.New(go.sha256.New, key)
				if !same_function(i.what(), form.under()) {
					fail(line, "go-function", "go."+i.full(), name, go_type_text(form, nil))
				}
				c.v.types[x] = go_value(form)
				a.how, a.item = "direct", i
				return a
			}
		}
		l, nameless := x.(*lambda_lit)
		if nameless {
			c.v.types[l] = &typ{kind: k_fn, lambda: l}
		} else if t := strip(c.value(x)); t.kind == k_go && c.fits(x, t, go_value(form)) {
			a.want = go_value(form)
			return a
		} else if t.kind != k_fn {
			fail(line, "wants-function", name, t)
		}
		if a.call = geer_callback(form.under(), u.letters); a.call == nil {
			fail(line, "go-no-type", name)
		}
		a.how = "func"
		return a
	}
	t := c.value(x)
	have := strip(t)
	if have.kind == k_fn {
		fail(line, "bad-arg", name, go_shown(form, u.letters), t)
	}
	if form.is("any") {
		a.how = "any"
		return a
	}
	switch {
	case have.kind == k_text && form.kind == f_slice && form.elem.is_byte(): // not net.IP, that would be nonsense
		a.how, a.want = "text", text_t
	case have.kind == k_text && (form.is("rune") || form.is("byte")):
		a.how, a.want = form.name, text_t
	case form.is_error() && have.kind == k_text:
		a.how, a.want = "error", maybe_of(text_t)
	case form.is_interface() && (have.kind == k_text || have.kind == k_bytes) && reads_text(form):
		a.how, a.want = "reader", have
	default:
		a.want = geer_type(form, u.letters)
	}
	if a.want.kind == k_go && under_generic(a.want, t) || !c.fits(x, t, a.want) {
		if is_kind(a.want, k_int) && is_kind(have, k_float) {
			fail(line, "wants-whole", name)
		}
		fail(line, "bad-arg", name, go_shown(form, u.letters), t)
	}
	return a
}

// under_generic refuses a value that could be anything where Go wants something of its own.
func under_generic(want, have *typ) bool {
	have = strip(have)
	return have.kind == k_var && len(have.fields) > 0
}

// reads_text is true for io.Reader and its relatives, which can read a text of Geer.
func reads_text(form *go_form) bool {
	return golib().find_type("strings.Reader").by_pointer[form.name]
}

// same_function compares two function types. A result may also be something that fits,
// where the wanted function is generic and takes any hash.
func same_function(have, want *go_form) bool {
	if len(have.inputs) != len(want.inputs) || len(have.results) != len(want.results) || have.spread != want.spread {
		return false
	}
	for i := range have.inputs {
		if have.inputs[i].form.text != want.inputs[i].form.text {
			return false
		}
	}
	for i := range have.results {
		h, w := have.results[i].form, want.results[i].form
		if h.text != w.text && !(strings.Contains(want.text, "$") && h.flows_into(w)) {
			return false
		}
	}
	return true
}

// go_take_function works out a function of the program that Go is going to call.
func (c *checker) go_take_function(line int, u *go_use, name string, a *go_arg) {
	if a.how != "func" {
		return
	}
	inputs, result := a.call.args[:len(a.call.args)-1], a.call.args[len(a.call.args)-1]
	wants_nothing := is_kind(result, k_none)
	var t *typ
	who := "fn"
	if l, ok := a.x.(*lambda_lit); ok {
		if wants_nothing {
			c.dropped, _ = l.body.(*binary)
		}
		t = c.lambda(l, inputs, name)
		if wants_nothing || !is_kind(t, k_none) && c.fits(l.body, t, result) {
			return
		}
	} else {
		f := real(c.v.types[a.x]).fn
		a.back = c.call_function(f, append([]*typ{}, inputs...), nil, line)
		t, who = a.back.result, f.name
		if wants_nothing || !is_kind(t, k_none) && c.back_fits(t, result) {
			return
		}
	}
	fail(line, "callback-result", who, name, result, t)
}

// back_fits is fits for the result of a whole function. The code around the call converts it.
func (c *checker) back_fits(have, want *typ) bool { return c.fits(nil, have, want) }

// go_make is a new value of a Go type: go.strings.Builder(), go.time.Duration(5),
// go.http.Client({Timeout: 5 * go.time.Second}).
func (c *checker) go_make(x *call_expr, i *go_item) *typ {
	line, name := x.callee.at(), "go."+i.full()
	form := &go_form{kind: f_named, name: i.home.path + "." + i.name}
	form.text = form.name
	u := &go_use{item: i, form: form, makes: true, fill: -1, shape: "one"}
	under := i.what()
	if len(x.args) > 1 {
		fail(line, "builtin-count", name, name+"()")
	}
	switch {
	case under.text == "interface":
		c.go_refuse(line, i, "make")
	case under.text == "struct":
		if !strings.Contains(i.flags, "v") {
			u.form = &go_form{kind: f_pointer, elem: form, text: "*" + form.text}
		}
		if len(x.args) == 0 {
			break
		}
		r, ok := x.args[0].(*record_lit)
		if !ok {
			fail(line, "go-make-record", name)
		}
		c.v.types[r] = none_t
		for n, field := range r.names {
			m := i.members[field]
			if m == nil || m.kind != 'D' {
				fields := []string{}
				for _, f := range i.order {
					if i.members[f].kind == 'D' {
						fields = append(fields, f)
					}
				}
				if len(fields) == 0 {
					fail(line, "go-no-fields", name)
				}
				fail_near(r.values[n].at(), i.full(), field, fields)
			}
			c.go_since(m, line)
			if geer_type(m.what(), nil) == nil {
				c.go_refuse(line, m, "type")
			}
			u.names = append(u.names, field)
			u.args = append(u.args, c.go_take(r.values[n].at(), u, m.full(), r.values[n], m.what()))
		}
		for _, a := range u.args {
			c.go_take_function(a.x.at(), u, name, a)
		}
	default:
		if geer_type(under, nil) == nil {
			c.go_refuse(line, i, "type")
		}
		if len(x.args) == 0 {
			if under.kind == f_func {
				fail(line, "builtin-count", name, name+"(fn)")
			}
			break
		}
		if under.bytes_like() {
			if t := strip(c.value(x.args[0])); t.kind == k_text { // go.net.IP("1.2.3.4") would be nonsense
				fail(line, "bad-arg", name, bytes_t, t)
			}
		}
		a := c.go_take(line, u, name, x.args[0], under)
		c.go_take_function(line, u, name, a)
		u.args = []*go_arg{a}
	}
	c.v.calls[x] = &call_info{native: u, result: go_value(u.form)}
	return c.v.calls[x].result
}

// go_fits is fits for values where one side comes from Go.
func (c *checker) go_fits(h, w *typ) bool {
	if h.kind == k_go && w.kind == k_go {
		return h.native.flows_into(w.native)
	}
	if h.kind == k_go {
		p := go_plain(h)
		return p != nil && (is_kind(p, k_int) && w.kind == k_float || unify(w, p))
	}
	p := go_plain(w)
	return p != nil && (h.kind == k_int && is_kind(p, k_float) || unify(p, h))
}

// bare turns a Go value into the Geer value it stands for, where an operator needs one:
// 2 * go.time.Second, for name, values in response.Header
func (c *checker) bare(x expr, t *typ) *typ {
	if p := go_plain(t); p != nil {
		c.v.wants[x] = p
		return p
	}
	return t
}

// go_equal says how == works for a Go type: with one of its methods, plain, or not at all.
// Without the methods, two equal big numbers would look different.
func go_equal(f *go_form) string {
	i := f.item()
	if i != nil && own_kind(i.members["Equal"], f, "bool") {
		return "Equal"
	}
	if by := go_order(f); by != "" {
		return by
	}
	if f.kind == f_named && (i == nil || !strings.Contains(i.flags, "c")) {
		return ""
	}
	return "plain"
}

// go_order is the method that puts two values of a Go type in order, for times and big numbers.
func go_order(f *go_form) string {
	if i := f.item(); i != nil {
		for _, name := range []string{"Compare", "Cmp"} {
			if own_kind(i.members[name], f, "int") {
				return name
			}
		}
	}
	return ""
}

// own_kind is true for a method that takes one more value of its own type.
func own_kind(m *go_item, f *go_form, result string) bool {
	if m == nil || m.kind != 'M' {
		return false
	}
	w := m.what()
	return len(w.inputs) == 1 && w.inputs[0].form.text == f.text && len(w.results) == 1 && w.results[0].form.is(result)
}

// quiet is true for functions that only work something out, so dropping the result is a mistake.
func (u *go_use) quiet() bool {
	if u.item == nil || u.item.kind != 'F' || u.item.home.flags != "" || u.item.flags != "" || u.shape == "none" {
		return false
	}
	for _, in := range u.form.inputs {
		switch k := in.form.under().kind; {
		case k == f_pointer || k == f_func || in.form.is_interface() || in.form.is("any") || k == f_slice && !in.form.elem.is_byte():
			return false
		}
	}
	return len(u.form.inputs) > 0
}

// ---- for people ----

// go_shown is a Go type in the words of messages.
func go_shown(f *go_form, letters map[string]*typ) *typ {
	if t := geer_type(f, letters); t != nil {
		return t
	}
	return go_value(f)
}

// go_type_text names a type for usage lines and `geer lib`.
func go_type_text(f *go_form, letters map[string]*typ) string {
	if f.is("any") {
		return "any"
	}
	if f.is_error() {
		return "text or none"
	}
	if u := f.under(); u.kind == f_func {
		if t := geer_callback(u, map[string]*typ{}); t != nil {
			parts := []string{}
			for _, in := range u.inputs {
				parts = append(parts, go_type_text(in.form, letters))
			}
			text := "fn(" + strings.Join(parts, ", ") + ")"
			if !is_kind(t.args[len(t.args)-1], k_none) {
				text += " => " + go_type_text(u.results[0].form, letters)
			}
			return text
		}
	}
	if f.kind == f_letter {
		return f.name
	}
	if f.kind == f_slice && !f.elem.is_byte() {
		return "list<" + go_type_text(f.elem, letters) + ">"
	}
	if f.kind == f_map {
		return "map<" + go_type_text(f.key, letters) + ", " + go_type_text(f.elem, letters) + ">"
	}
	if strings.HasPrefix(f.text, "iter.Seq[") {
		return "list<" + go_type_text(f.args[0], letters) + ">"
	}
	t := geer_type(f, map[string]*typ{})
	if t == nil {
		return f.short_text()
	}
	switch t.kind {
	case k_int:
		return "int"
	case k_float:
		return "number"
	case k_bool:
		return "bool"
	case k_text:
		return "text"
	case k_bytes:
		return "bytes"
	case k_list:
		return "list<" + go_type_text(f.elem, letters) + ">"
	}
	return f.short_text()
}

// go_usage shows how a function is called: strings.Repeat(s: text, count: int) => text
func go_usage(name string, u *go_use) string {
	try := &go_use{item: u.item, form: u.form, fill: -1}
	inputs, reason := try.plan()
	if reason != "" {
		return name
	}
	parts := []string{}
	for n, in := range inputs {
		text := go_type_text(in.form, nil)
		if n == try.fill {
			parts = append(parts, "count: int")
			continue
		}
		if in.name != "_" {
			text = in.name + ": " + text
		}
		if try.form.spread && n == len(inputs)-1 {
			text += ", ..."
		}
		parts = append(parts, text)
	}
	text := name + "(" + strings.Join(parts, ", ") + ")"
	of := func(n int) string {
		if n == 0 && try.fill >= 0 {
			return "bytes"
		}
		return go_type_text(try.results[n].form, nil)
	}
	switch try.shape {
	case "one":
		if try.fresh {
			return text + " => bytes"
		}
		return text + " => " + of(0)
	case "maybe":
		return text + " => " + strings.TrimSuffix(of(0), " or none") + " or none"
	case "record":
		fields := []string{}
		for n, f := range try.result().fields {
			fields = append(fields, f+": "+of(n))
		}
		return text + " => {" + strings.Join(fields, ", ") + "}"
	}
	return text
}

// go_names lists what a package or a type offers, in order.
func go_names(items map[string]*go_item, kinds string) []string {
	out := []string{}
	for name, i := range items {
		if strings.IndexByte(kinds, i.kind) >= 0 {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func (f *go_form) String() string { return fmt.Sprintf("%d:%s", f.kind, f.text) }

// go_simple is go_plain for numbers, texts and true/false only, and leaves the rest alone.
func go_simple(t *typ) *typ {
	if p := go_plain(t); p != nil && plain(p) {
		return p
	}
	return t
}

// go_kept is a Go function that lies in a name or a field, like the cancel of a context.
func (c *checker) go_kept(x expr) *go_use {
	t := strip(c.value(x))
	if t.kind != k_go || t.native.under().kind != f_func {
		return nil
	}
	c.solid(x)
	return &go_use{recv: x, form: t.native.under(), fill: -1}
}

// keeps_place is true for a name or a field, where a method can change the value itself.
func keeps_place(x expr) bool {
	switch x.(type) {
	case *name_expr, *field_expr:
		return true
	}
	return false
}

// changes_first are the built-ins that change the list or map they get.
var changes_first = map[string]bool{"append": true, "insert": true, "pop": true, "remove": true, "remove_at": true}

// from_go is true for a list or map that was made from something inside a Go value.
// Changing it would change only the copy.
func (c *checker) from_go(x expr, t *typ) bool {
	if t.kind == k_go {
		return true
	}
	f, ok := x.(*field_expr)
	return ok && c.v.calls[f] != nil && c.v.calls[f].native != nil
}
