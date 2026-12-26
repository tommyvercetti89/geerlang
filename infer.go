package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type variable struct {
	name    string
	t       *typ
	line    int
	go_name string
	owner   *version
	shared  bool // a function reads it from outside
}

// version is one function compiled for one set of input types.
type version struct {
	fn       *fn_decl
	key      string
	params   []*typ
	result   *typ
	vars     map[string]*variable
	ended    map[string]int // loop names whose loop is over, with its line
	order    []*variable
	names    map[expr]*variable
	walks    map[*for_stmt][]*variable
	lambdas  map[*lambda_lit][]*variable
	types    map[expr]*typ
	wants    map[expr]*typ // the type the place around an expression asks for
	calls    map[expr]*call_info
	catches  map[*binary]string
	globals  map[*variable]bool
	open     bool
	settled  bool
	recurses bool
	go_name  string
}

type call_info struct {
	target *version
	sig    *signature
	args   []expr
	backs  map[int]*version // functions handed to a built-in
	result *typ
	native *go_use     // something from Go's library
	field  *field_expr // receiver of a call to a Geer function in a record
}

// flow tracks which names surely have a value at this point.
type flow struct {
	set  map[string]bool
	dead bool
}

func (f flow) copy() flow {
	c := flow{map[string]bool{}, f.dead}
	for k := range f.set {
		c.set[k] = true
	}
	return c
}

func merge(flows []flow) flow {
	var out *flow
	for _, f := range flows {
		if f.dead {
			continue
		}
		if out == nil {
			c := f.copy()
			out = &c
			continue
		}
		for k := range out.set {
			if !f.set[k] {
				delete(out.set, k)
			}
		}
	}
	if out == nil {
		return flow{map[string]bool{}, true}
	}
	return *out
}

type restart struct{}

type checker struct {
	units    []*unit
	versions []*version
	stack    []*version
	v        *version
	flow     flow
	breaks   []*[]flow
	widen    map[string]bool // number names that turned out to need decimals
	hollow   map[string]bool // names that turned out to hold none at times
	later    []func()
	inner    []*variable // inputs of the nameless functions around this spot, nearest last
	dropped  *binary     // an or on a line of its own, whose value nobody keeps
	newest   *go_item    // the newest part of Go's library in use
	std_in   bool        // go.os.Stdin is in use
	std_out  bool        // go.os.Stdout or Stderr is in use
}

func check(units []*unit) *checker {
	defer func() { stretch_field = nil }()
	c := &checker{units: units, widen: map[string]bool{}, hollow: map[string]bool{}}
	stretch_field = c.stretch_field
	for tries := 0; !c.round(); tries++ {
		if tries > 10_000 {
			panic("the inference never settles")
		}
	}
	return c
}

// round runs the whole inference once. It starts over when a whole number variable
// later receives a decimal, this time knowing better.
func (c *checker) round() (done bool) {
	defer func() {
		if r := recover(); r != nil {
			if p, ok := r.(*problem); ok && p.file == "" {
				p.file = c.v.fn.unit.label()
			}
			if _, ok := r.(restart); !ok {
				panic(r)
			}
			done = false
		}
	}()
	c.versions, c.stack, c.breaks, c.later, c.inner = nil, nil, nil, nil, nil
	for _, u := range c.units {
		for _, f := range u.prog.order {
			f.used = false
		}
		top := &fn_decl{body: u.prog.body, locals: map[string]bool{}, unit: u}
		collect_names(top.body, top.locals)
		u.top = c.new_version(top, nil)
		u.final = flow{set: map[string]bool{}}
	}
	for _, u := range c.units {
		c.v = u.top
		c.flow = flow{set: map[string]bool{}}
		c.stack = []*version{u.top}
		c.block(u.prog.body)
		u.final = c.flow
	}
	for _, u := range c.units {
		c.v = u.top
		c.unused_functions()
	}
	for i := 0; i < len(c.later); i++ {
		c.later[i]()
	}
	for _, v := range c.versions {
		for _, name := range v.order {
			if is_kind(strip(name.t), k_none) {
				c.v = v
				fail(name.line, "gives-nothing")
			}
		}
	}
	return true
}

func (c *checker) new_version(f *fn_decl, params []*typ) *version {
	v := &version{fn: f, key: types_key(params), params: params, result: new_var(), vars: map[string]*variable{}, ended: map[string]int{}, names: map[expr]*variable{}, walks: map[*for_stmt][]*variable{}, lambdas: map[*lambda_lit][]*variable{}, types: map[expr]*typ{},
		wants: map[expr]*typ{}, calls: map[expr]*call_info{}, catches: map[*binary]string{}, globals: map[*variable]bool{}}
	c.versions = append(c.versions, v)
	nested := 0
	for _, other := range c.stack {
		if other.fn == f {
			nested++
		}
	}
	if nested > 40 || len(c.versions) > 5000 {
		fail(f.line, "too-many-versions", f.name)
	}
	return v
}

// ---- functions ----

func (c *checker) call_function(f *fn_decl, args []*typ, nodes []expr, line int) *version {
	if len(args) != len(f.params) {
		fail(line, "arg-count", f.name, len(f.params), len(args), f.name+"("+strings.Join(f.params, ", ")+")")
	}
	f.used = true
	key := types_key(args)
	known := !strings.Contains(key, "?")
	// A version that is still being worked out can call itself.
	for i := len(c.stack) - 1; i >= 0; i-- {
		v := c.stack[i]
		if v.fn != f || known && v.key != key && !strings.Contains(types_key(v.params), "?") {
			continue
		}
		same := attempt(func() bool {
			for n, a := range args {
				if is_kind(a, k_maybe) && !is_kind(v.params[n], k_maybe) && !is_kind(v.params[n], k_var) {
					return false // none has to reach the function, not stop at its door
				}
				var node expr
				if n < len(nodes) {
					node = nodes[n]
				}
				if !c.fits(node, a, v.params[n]) {
					return false
				}
			}
			return true
		})
		if !same {
			for _, node := range nodes {
				delete(c.v.wants, node)
			}
			continue
		}
		for _, w := range c.stack[i:] {
			w.recurses = true
		}
		c.need_globals(v, line)
		return v
	}
	for _, v := range c.versions {
		if known && v.fn == f && !v.open && v.key == key && v.settled && c.current(v) {
			c.need_globals(v, line)
			return v
		}
	}
	v := c.new_version(f, args)
	v.open = true
	old_v, old_flow, old_breaks, old_inner := c.v, c.flow, c.breaks, c.inner
	c.v, c.flow, c.breaks, c.inner = v, flow{set: map[string]bool{}}, nil, nil
	c.stack = append(c.stack, v)
	value := new_var() // what earlier rounds found out about the result
	if c.widen[c.wide_key("=")] {
		value = float_t
	}
	if c.hollow[c.wide_key("=")] {
		value = maybe_of(value)
	}
	v.result.link = value
	for i, name := range f.params {
		c.give(f.line, name, args[i], nil)
	}
	c.block(f.body)
	if !c.flow.dead {
		if t := real(v.result); t.kind == k_var {
			t.link = none_t
		} else if t.kind != k_none {
			fail(f.line, "missing-return", f.name)
		}
	}
	c.stack = c.stack[:len(c.stack)-1]
	c.v, c.flow, c.breaks, c.inner = old_v, old_flow, old_breaks, old_inner
	v.open = false
	v.settled = resolved(v.result) // an empty list may still become a list of anything
	c.need_globals(v, line)
	return v
}

// need_globals makes sure the outer variables a function reads already have a value.
func (c *checker) need_globals(v *version, line int) {
	for g := range v.globals {
		if c.v != c.top() {
			c.v.globals[g] = true
		} else if !c.ready(g) {
			fail(line, "early-use", v.fn.name, g.name)
		}
	}
}

// ready says whether an outer name has a value now. Other files have run completely or not at all.
func (c *checker) ready(g *variable) bool {
	if g.owner == c.v {
		return c.flow.set[g.name] || c.flow.dead
	}
	return g.owner.fn.unit.final.set[g.name]
}

func (c *checker) top() *version { return c.v.fn.unit.top }

func (c *checker) file() *program { return c.v.fn.unit.prog }

// file_of gives the other .geer file a name stands for, if it does.
func (c *checker) file_of(x expr) *unit {
	n, ok := x.(*name_expr)
	if !ok || modules[n.name] || c.has_variable(n.name) {
		return nil
	}
	return c.v.fn.unit.uses[n.name]
}

// current is false when a function read a loop name of an earlier loop.
func (c *checker) current(v *version) bool {
	for g := range v.globals {
		if g.owner.vars[g.name] != g {
			return false
		}
	}
	return true
}

// unused_functions still get their names checked, though not their types.
func (c *checker) unused_functions() {
	for _, f := range c.file().order {
		if f.used {
			continue
		}
		known := map[string]bool{}
		for _, p := range f.params {
			known[p] = true
		}
		for n := range f.locals {
			known[n] = true
		}
		for _, n := range lambda_names(f.body) {
			known[n] = true
		}
		walk_block(f.body, func(x expr) {
			if n, ok := x.(*name_expr); ok {
				if !known[n.name] && !c.top().fn.locals[n.name] && c.file().fns[n.name] == nil && builtins[n.name] == nil && !modules[n.name] && c.v.fn.unit.uses[n.name] == nil && n.name != "print" && n.name != "write" {
					c.unknown(n.line, n.name)
				}
			}
		})
	}
}

// ---- names ----

func (c *checker) wide_key(name string) string {
	return c.v.fn.unit.name + "." + c.v.fn.name + "|" + c.v.key + "|" + name
}

// give stores a value of type t in a name.
func (c *checker) give(line int, name string, t *typ, node expr) *variable {
	t = real(t)
	if t.kind == k_none {
		fail(line, "gives-nothing")
	}
	v := c.v.vars[name]
	first := line
	if v != nil {
		first = v.line
	}
	key := c.wide_key(name) + "@" + strconv.Itoa(first)
	if v == nil {
		v = &variable{owner: c.v, name: name, t: t, line: line, go_name: "v" + strconv.Itoa(len(c.v.order)) + "_" + name}
		if c.v == c.top() {
			v.go_name = "g" + strconv.Itoa(c.v.fn.unit.index) + "_" + strconv.Itoa(len(c.v.order)) + "_" + name
		}
		if c.widen[key] {
			v.t = with_decimals(t)
		}
		if c.hollow[key] && !is_kind(v.t, k_maybe) {
			v.t = maybe_of(v.t)
		}
		c.v.vars[name] = v
		c.v.order = append(c.v.order, v)
	}
	c.stretch(key, v.t, t)
	if !c.fits(node, t, v.t) {
		fail(line, "type-change", name, v.t, v.line, t)
	}
	c.flow.set[name] = true
	return v
}

func with_decimals(t *typ) *typ {
	if is_kind(t, k_int) {
		return float_t
	}
	if is_kind(t, k_maybe) && is_kind(real(t).args[0], k_int) {
		return maybe_of(float_t)
	}
	return t
}

// stretch starts the inference over when a name was thought to be simpler than it is.
func (c *checker) stretch(key string, old, t *typ) {
	// A name known to need decimals takes them before anything else can settle it as a whole number.
	if open := strip(old); open.kind == k_var && len(open.fields) == 0 && c.widen[key] && (is_kind(strip(t), k_int) || is_kind(strip(t), k_var)) {
		open.link = float_t
	}
	again := false // only a new flag may start over, or this would never end
	if is_kind(strip(old), k_int) && is_kind(strip(t), k_float) && !c.widen[key] {
		c.widen[key], again = true, true
	}
	if k := real(old).kind; is_kind(t, k_maybe) && k != k_maybe && k != k_var && !c.hollow[key] {
		c.hollow[key], again = true, true
	}
	if again {
		panic(restart{})
	}
}

func field_key(r *record_lit, name string) string { return fmt.Sprintf("%p.%s", r, name) }

// stretch_field does for record fields what stretch does for names.
func (c *checker) stretch_field(record *typ, name string, x, y *typ) {
	x, y = real(x), real(y)
	hollow := x.kind == k_maybe && y.kind != k_maybe && y.kind != k_var || y.kind == k_maybe && x.kind != k_maybe && x.kind != k_var
	a, b := strip(x).kind, strip(y).kind
	decimal := a == k_int && b == k_float || a == k_float && b == k_int
	again := false
	for _, r := range record.born {
		key := field_key(r, name)
		if hollow && !c.hollow[key] {
			c.hollow[key], again = true, true
		}
		if decimal && !c.widen[key] {
			c.widen[key], again = true, true
		}
	}
	if again {
		panic(restart{})
	}
}

// fits checks a value against the type it goes into and notes that type for later.
// Whole numbers fit into decimals. A value fits where none is also allowed, and the
// other way round it is checked while running, unless it is the word none itself.
func (c *checker) fits(node expr, have, want *typ) bool {
	h, w := real(have), real(want)
	if is_none(node) && w.kind != k_maybe && w.kind != k_var && !(w.kind == k_go && w.native.can_be_nil()) {
		return false
	}
	if node != nil {
		c.v.wants[node] = want
	}
	if h.kind == k_var || w.kind == k_var {
		return unify(w, h)
	}
	h, w = strip(h), strip(w)
	if (h.kind == k_go || w.kind == k_go) && h.kind != k_var && w.kind != k_var {
		return c.go_fits(h, w)
	}
	return h.kind == k_int && w.kind == k_float || unify(w, h)
}

// solid is value for places that can't work with none.
func (c *checker) solid(x expr) *typ {
	t := real(c.value(x))
	if t.kind == k_maybe {
		if _, ok := x.(*none_lit); ok {
			fail(x.at(), "none-use")
		}
		c.v.wants[x] = t.args[0]
	}
	return strip(t)
}

func (c *checker) read_name(x *name_expr) *typ {
	name := x.name
	if v := c.inner_name(name); v != nil {
		c.v.names[x] = v
		return v.t
	}
	if v := c.v.vars[name]; v != nil {
		c.v.names[x] = v
		if !c.flow.set[name] && !c.flow.dead {
			fail(x.line, "maybe-unset", name, v.line)
		}
		return v.t
	}
	if line := c.v.ended[name]; line > 0 {
		fail(x.line, "loop-ended", name, line)
	}
	if c.v != c.top() {
		if c.v.fn.locals[name] {
			if c.top().fn.locals[name] {
				fail(x.line, "global-change", name)
			}
			fail(x.line, "used-before", name)
		}
		if v := c.top().vars[name]; v != nil {
			c.v.globals[v] = true
			c.v.names[x] = v
			v.shared = true
			return v.t
		}
		if c.top().fn.locals[name] {
			fail(x.line, "used-before", name)
		}
	} else if c.v.fn.locals[name] {
		fail(x.line, "used-before", name)
	}
	if f := c.file().fns[name]; f != nil {
		return &typ{kind: k_fn, fn: f}
	}
	if builtins[name] != nil || name == "print" || name == "write" {
		fail(x.line, "builtin-value", name)
	}
	if modules[name] {
		fail(x.line, "module-value", name)
	}
	c.unknown(x.line, name)
	return nil
}

func (c *checker) inner_name(name string) *variable {
	for i := len(c.inner) - 1; i >= 0; i-- {
		if c.inner[i].name == name {
			return c.inner[i]
		}
	}
	return nil
}

// lambda works out a function without a name, right where it stands. It sees every name around it.
func (c *checker) lambda(l *lambda_lit, inputs []*typ, user string) *typ {
	if len(l.params) != len(inputs) {
		fail(l.line, "lambda-count", user, len(inputs), len(l.params))
	}
	old := c.inner
	var own []*variable
	for i, p := range l.params {
		own = append(own, &variable{owner: c.v, name: p, t: inputs[i], line: l.line, go_name: "l" + strconv.Itoa(len(c.v.lambdas)) + "_" + strconv.Itoa(i) + "_" + p})
	}
	c.v.lambdas[l] = own
	c.inner = append(old[:len(old):len(old)], own...)
	if may_give_nothing[user] {
		c.dropped, _ = l.body.(*binary)
	}
	t := c.infer(l.body)
	c.inner = old
	return t
}

func lambda_names(body []stmt) []string {
	var out []string
	walk_block(body, func(x expr) {
		if l, ok := x.(*lambda_lit); ok {
			out = append(out, l.params...)
		}
	})
	return out
}

func (c *checker) has_variable(name string) bool {
	return c.inner_name(name) != nil || c.v.vars[name] != nil || c.v.fn.locals[name] || c.top().vars[name] != nil
}

func (c *checker) unknown(line int, name string) { c.unknown_or(line, name, "unknown") }

func (c *checker) unknown_or(line int, name, code string) {
	switch name {
	case "None", "null", "nil", "undefined":
		fail(line, "foreign", name, "none")
	case "True", "False":
		fail(line, "foreign", name, strings.ToLower(name))
	case "str":
		fail(line, "foreign", name, "text")
	case "float", "double":
		fail(line, "foreign", name, "number")
	case "range":
		fail(line, "no-range")
	case "self", "this":
		fail(line, "no-class", name)
	case "len", "print":
	}
	best, best_line, distance := "", 0, 1+len(name)/3
	try := func(other string, at int) {
		if d := edits(name, other); d < distance || d == distance && best != "" && best_line == 0 && at > 0 {
			best, best_line, distance = other, at, d
		}
	}
	for _, v := range []*version{c.v, c.top()} {
		for _, n := range v.order {
			try(n.name, n.line)
		}
	}
	for _, f := range c.file().order {
		try(f.name, f.line)
	}
	for _, n := range sorted_builtins() {
		try(n, 0)
	}
	if best != "" && best_line > 0 {
		fail(line, "unknown-near", name, best, best_line)
	}
	if best != "" {
		fail(line, "unknown-builtin", name, best)
	}
	for _, m := range sorted_modules() {
		if builtins[m+"."+name] != nil {
			fail(line, "in-module", name, m+"."+name)
		}
	}
	fail(line, code, name)
}

func sorted_builtins() []string {
	out := []string{"print", "write", "true", "false"}
	for n := range builtins {
		if !strings.Contains(n, ".") {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

func sorted_modules() []string {
	out := []string{}
	for m := range modules {
		out = append(out, m)
	}
	sort.Strings(out)
	return out
}

// edits counts the letters to change to get from a to b. Swapping two neighbours counts once.
func edits(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}

// ---- statements ----

func (c *checker) block(body []stmt) {
	for _, s := range body {
		c.statement(s)
	}
}

func (c *checker) condition(x expr) {
	t := c.bare(x, c.solid(x))
	if !unify(t, bool_t) {
		fail(x.at(), "not-bool", t)
	}
}

func (c *checker) statement(s stmt) {
	switch s := s.(type) {
	case *assign_stmt:
		c.assign(s)
	case *expr_stmt:
		c.dropped, _ = s.x.(*binary)
		t := c.infer(s.x)
		if call, ok := s.x.(*call_expr); ok {
			if info := c.v.calls[call]; info != nil && info.native != nil && info.native.quiet() {
				fail(s.line, "unused-result", "go."+info.native.item.full(), "result = go."+info.native.item.full()+"(...)")
			} else if info != nil && info.sig != nil {
				if !info.sig.effect && real(t).kind != k_none {
					fail(s.line, "unused-result", short_name(info.sig.name), example_use(call, info))
				}
				if info.sig.result == "z" {
					c.flow.dead = true
				}
			}
			return
		}
		if b, ok := s.x.(*binary); ok && b.op == "or" {
			return
		}
		if cmp, ok := s.x.(*compare); ok && len(cmp.ops) == 1 && cmp.ops[0] == "==" {
			fail(s.line, "lonely-equals")
		}
		if _, ok := s.x.(*name_expr); ok && is_kind(t, k_fn) {
			fail(s.line, "needs-parens", s.x.(*name_expr).name)
		}
		fail(s.line, "does-nothing")
	case *if_stmt:
		var ends []flow
		for i, cond := range s.conds {
			c.condition(cond)
			before := c.flow.copy()
			c.block(s.blocks[i])
			ends = append(ends, c.flow)
			c.flow = before
		}
		c.block(s.other)
		c.flow = merge(append(ends, c.flow))
	case *for_stmt:
		c.loop(s)
	case *break_stmt:
		b := c.breaks[len(c.breaks)-1]
		*b = append(*b, c.flow.copy())
		c.flow.dead = true
	case *continue_stmt:
		c.flow.dead = true
	case *return_stmt:
		t := none_t
		if s.value != nil {
			t = c.value(s.value)
		}
		c.give_back(s, t)
		c.flow.dead = true
	}
}

func (c *checker) give_back(s *return_stmt, t *typ) {
	v := c.v
	key := c.wide_key("=")
	c.stretch(key, v.result, t)
	if is_kind(t, k_none) && is_kind(v.result, k_maybe) { // a bare return is not the same as return none
		fail(s.line, "return-bare", v.fn.name)
	}
	if !c.fits(s.value, t, v.result) {
		fail(s.line, "return-mix", v.fn.name, v.result, t)
	}
}

func (c *checker) loop(s *for_stmt) {
	forever := s.over == nil && s.cond == nil
	if s.cond != nil {
		c.condition(s.cond)
	}
	var item, first *typ
	if s.over != nil {
		t := c.bare(s.over, c.solid(s.over))
		first = int_t
		switch t.kind {
		case k_list:
			item = t.args[0]
		case k_text:
			item = text_t
		case k_bytes:
			item = int_t
		case k_server:
			item = socket_t
		case k_data:
			item = data_t
		case k_map:
			item = t.args[0]
			if len(s.names) == 2 {
				first, item = t.args[0], t.args[1]
			}
		case k_int:
			fail(s.line, "loop-number")
		case k_var:
			fail(s.line, "unknown-yet")
		default:
			fail(s.line, "not-loopable", t)
		}
	}
	before := c.flow.copy()
	outer := map[string]*variable{}
	for _, name := range s.names {
		if !before.set[name] { // a new name that lives as long as the loop
			outer[name] = c.v.vars[name]
			delete(c.v.vars, name)
		}
	}
	if len(s.names) == 2 {
		c.v.walks[s] = []*variable{c.give(s.line, s.names[0], first, nil), c.give(s.line, s.names[1], item, nil)}
	} else if s.over != nil {
		c.v.walks[s] = []*variable{c.give(s.line, s.names[0], item, nil)}
	}
	var exits []flow
	c.breaks = append(c.breaks, &exits)
	c.block(s.body)
	c.breaks = c.breaks[:len(c.breaks)-1]
	for name, v := range outer {
		if v != nil {
			c.v.vars[name] = v
		} else {
			delete(c.v.vars, name)
			c.v.ended[name] = s.line
		}
	}
	if forever {
		c.flow = merge(exits)
		if before.dead {
			c.flow = before
		}
	} else {
		c.flow = before
	}
}

func (c *checker) assign(s *assign_stmt) {
	switch target := s.target.(type) {
	case *name_expr:
		if c.v != c.top() && s.aug && c.v.vars[target.name] == nil && c.top().fn.locals[target.name] {
			fail(s.line, "global-change", target.name)
		}
		if c.file().fns[target.name] != nil {
			fail(s.line, "fn-name-taken", target.name)
		}
		t := c.value(s.value)
		c.v.names[target] = c.give(s.line, target.name, t, s.value)
	case *index_expr:
		x := c.solid(target.x)
		if c.from_go(target.x, x) {
			fail(s.line, "go-copy")
		}
		i := c.bare(target.i, c.solid(target.i))
		t := c.value(s.value)
		switch x.kind {
		case k_list:
			c.v.types[target] = x.args[0]
			if !unify(i, int_t) {
				fail(s.line, "index-kind", i)
			}
			if !c.fits(s.value, t, x.args[0]) {
				fail(s.line, "list-mix", x.args[0], t)
			}
		case k_map:
			c.v.types[target] = x.args[1]
			if !c.fits(target.i, i, x.args[0]) {
				fail(s.line, "key-mix", x.args[0], i)
			}
			if !c.fits(s.value, t, x.args[1]) {
				fail(s.line, "map-mix", x.args[1], t)
			}
		case k_text:
			fail(s.line, "text-fixed")
		case k_bytes:
			fail(s.line, "bytes-fixed")
		case k_var:
			fail(s.line, "unknown-yet")
		case k_record:
			fail(s.line, "record-index")
		default:
			fail(s.line, "index-on", x)
		}
	case *field_expr:
		if u := c.file_of(target.x); u != nil {
			fail(s.line, "file-assign", u.name+"."+target.name, u.name)
		}
		if i := c.go_item(target); i != nil {
			fail(s.line, "go-name-set", "go."+i.full())
		}
		c.known_base(target.x)
		x := c.solid(target.x)
		if x.kind == k_go {
			c.go_store(s, target, x)
			return
		}
		t := c.value(s.value)
		if x.kind != k_record && x.kind != k_var {
			fail(s.line, "field-on", x, target.name)
		}
		field := c.record_field(target, x)
		c.v.types[target] = field
		if is_kind(t, k_maybe) || is_kind(strip(t), k_float) { // the other way round simply fits
			c.stretch_field(x, target.name, field, t)
		}
		if !c.fits(s.value, t, c.v.types[target]) {
			fail(s.line, "field-mix", target.name, c.v.types[target], t)
		}
	}
}

func (c *checker) record_field(x *field_expr, t *typ) *typ {
	if i := t.field(x.name); i >= 0 {
		return t.args[i]
	}
	if t.kind == k_var { // not known yet, so remember what it has to have
		t.fields = append(t.fields, x.name)
		t.args = append(t.args, new_var())
		return t.args[len(t.args)-1]
	}
	for _, f := range t.fields {
		if edits(f, x.name) <= 1+len(f)/3 {
			fail(x.line, "field-near", x.name, f)
		}
	}
	fail(x.line, "field-missing", x.name, strings.Join(t.fields, ", "))
	return nil
}

// ---- expressions ----

// value is infer for places that need an actual value.
func (c *checker) value(x expr) *typ {
	t := c.infer(x)
	if is_kind(t, k_none) {
		fail(x.at(), "gives-nothing")
	}
	return t
}

func (c *checker) infer(x expr) *typ {
	t := c.infer_new(x)
	c.v.types[x] = t
	return t
}

func (c *checker) infer_new(x expr) *typ {
	switch x := x.(type) {
	case *int_lit:
		return int_t
	case *float_lit:
		return float_t
	case *bool_lit:
		return bool_t
	case *none_lit:
		return maybe_of(new_var())
	case *text_lit:
		for _, p := range x.parts {
			if p.x != nil {
				c.value(p.x)
			}
		}
		return text_t
	case *name_expr:
		return c.read_name(x)
	case *list_lit:
		return list_of(c.same(x.items, "list-mix"))
	case *map_lit:
		k := c.same(x.keys, "key-mix")
		c.must(x.line, k, "k", "key-kind")
		return map_of(k, c.same(x.values, "map-mix"))
	case *record_lit:
		t := &typ{kind: k_record, fields: x.names, born: []*record_lit{x}}
		for i, v := range x.values {
			have := c.value(v)
			want, key := have, field_key(x, x.names[i])
			if c.widen[key] {
				want = with_decimals(have)
			}
			if c.hollow[key] && !is_kind(want, k_maybe) {
				want = maybe_of(want)
			}
			c.fits(v, have, want)
			t.args = append(t.args, want)
		}
		return t
	case *range_expr:
		for _, end := range []expr{x.from, x.to} {
			if t := c.bare(end, c.solid(end)); !unify(t, int_t) {
				fail(x.line, "range-kind", t)
			}
		}
		return list_of(int_t)
	case *unary:
		t := c.bare(x.x, c.solid(x.x))
		if x.op == "not" {
			if !unify(t, bool_t) {
				fail(x.line, "not-bool", t)
			}
			return bool_t
		}
		if is_kind(t, k_var) {
			unify(t, int_t)
		}
		if x.op == "~" {
			if !is_kind(t, k_int) {
				fail(x.line, "bits-on", "~", t)
			}
			return int_t
		}
		if !is_number(t) {
			fail(x.line, "math-on", "-", t)
		}
		return t
	case *binary:
		return c.binary(x)
	case *compare:
		return c.compare(x)
	case *index_expr:
		return c.index(x)
	case *field_expr:
		return c.field(x)
	case *call_expr:
		return c.call(x)
	case *lambda_lit:
		fail(x.line, "lambda-place")
	}
	panic("unknown expression")
}

// same finds the one type all items share.
func (c *checker) same(items []expr, code string) *typ {
	t := new_var()
	hollow := false
	for _, x := range items {
		have := c.value(x)
		if is_kind(strip(have), k_float) {
			t = float_t
		}
		hollow = hollow || is_kind(have, k_maybe)
	}
	if hollow {
		t = maybe_of(t)
	}
	for _, x := range items {
		if !c.fits(x, c.v.types[x], t) {
			fail(x.at(), code, t, c.v.types[x])
		}
	}
	return t
}

// must checks a rule about a type now, or at the end when the type is not known yet.
func (c *checker) must(line int, t *typ, letter, code string) {
	v := c.v
	rule := func() {
		c.v = v
		if !allowed(t, letter) {
			fail(line, code, t)
		}
	}
	if is_kind(t, k_var) {
		c.later = append(c.later, rule)
		return
	}
	rule()
}

func (c *checker) binary(x *binary) *typ {
	switch x.op {
	case "or":
		return c.or(x)
	case "and":
		c.condition(x.l)
		c.condition(x.r)
		return bool_t
	}
	l, r := c.bare(x.l, c.solid(x.l)), c.bare(x.r, c.solid(x.r))
	if l.kind == k_data || r.kind == k_data {
		fail(x.line, "math-data")
	}
	if x.op == "*" {
		if (l.kind == k_text || l.kind == k_bytes) && unify(r, int_t) {
			return l
		}
		if l.kind == k_list && unify(r, int_t) {
			return l
		}
	}
	if strings.Contains(" & | ^ << >> ", " "+x.op+" ") {
		for _, side := range []*typ{l, r} {
			if !unify(side, int_t) {
				fail(x.line, "bits-on", x.op, side)
			}
		}
		return int_t
	}
	if x.op == "+" {
		if l.kind == k_bytes || r.kind == k_bytes {
			if !unify(l, r) {
				fail(x.line, "bytes-plus", l, r)
			}
			return bytes_t
		}
		if l.kind == k_text && r.kind == k_text {
			return text_t
		}
		if l.kind == k_text || r.kind == k_text {
			if l.kind == k_var || r.kind == k_var {
				unify(l, r)
				return text_t
			}
			fail(x.line, "text-plus", l, r)
		}
		if l.kind == k_list || r.kind == k_list {
			if !unify(l, r) {
				fail(x.line, "list-plus", l, r)
			}
			return l
		}
	}
	if l.kind == k_var || r.kind == k_var {
		unify(l, r)
		if is_kind(l, k_var) {
			unify(l, int_t)
		}
		l, r = real(l), real(r)
	}
	if !is_number(l) {
		fail(x.line, "math-on", x.op, l)
	}
	if !is_number(r) {
		fail(x.line, "math-on", x.op, r)
	}
	if x.op == "/" || l.kind == k_float || r.kind == k_float {
		c.fits(x.l, l, float_t)
		c.fits(x.r, r, float_t)
		return float_t
	}
	return int_t
}

// or is logic between true/false values. For anything else it catches a failure.
func (c *checker) or(x *binary) *typ {
	dropped := c.dropped == x
	left := real(c.infer(x.l))
	hollow := left.kind == k_maybe
	l := strip(left)
	if hollow {
		c.v.wants[x.l] = l
	}
	if l.kind == k_bool {
		c.condition(x.r)
		c.v.catches[x] = "logic"
		if _, ok := x.l.(*index_expr); ok || hollow {
			c.v.catches[x] = "maybe"
		}
		return bool_t
	}
	if !hollow && !can_fail(x.l) && !c.is_input(x.l) {
		fail(x.line, "or-nothing", l)
	}
	if l.kind == k_none {
		c.infer(x.r)
		c.v.catches[x] = "do"
		return none_t
	}
	c.v.catches[x] = "value"
	right := real(c.infer(x.r))
	if right.kind == k_none {
		if !dropped {
			fail(x.line, "gives-nothing")
		}
		c.v.catches[x] = "do"
		return none_t
	}
	r := strip(right)
	if l.kind == k_data && r.kind != k_data && plain(r) {
		c.v.wants[x.r] = data_t
		return data_t
	}
	result := l
	if l.kind == k_int && r.kind == k_float {
		result = float_t
	}
	if right.kind == k_maybe { // both sides may be empty: a.next or b.next, int(t) or none
		c.v.catches[x] = "chain"
		result = maybe_of(result)
	}
	if !c.fits(x.r, right, result) {
		fail(x.line, "or-mix", l, r)
	}
	c.v.wants[x.l] = result
	return result
}

// is_input is true for the inputs of a function. One call may hand over none and the next a
// value, so `end or ""` has to be fine in both versions.
func (c *checker) is_input(x expr) bool {
	n, ok := x.(*name_expr)
	if !ok {
		return false
	}
	for i := range c.v.params {
		if c.v.order[i] == c.v.names[n] {
			return true
		}
	}
	return false
}

func plain(t *typ) bool {
	k := real(t).kind
	return k == k_int || k == k_float || k == k_text || k == k_bool
}

func can_fail(x expr) bool {
	switch x := x.(type) {
	case *call_expr, *index_expr, *field_expr:
		return true
	case *binary:
		return x.op != "and"
	case *unary:
		return can_fail(x.x)
	}
	return false
}

func (c *checker) compare(x *compare) *typ {
	decimals, in, hollow := false, false, false
	for _, e := range x.xs {
		t := real(c.value(e))
		decimals = decimals || is_kind(go_simple(strip(t)), k_float)
		hollow = hollow || t.kind == k_maybe
	}
	for _, op := range x.ops {
		in = in || op == "in" || op == "not in"
	}
	if in {
		if len(x.ops) > 1 {
			fail(x.line, "chain-in")
		}
		c.contains(x)
		return bool_t
	}
	equality := len(x.ops) == 1 && (x.ops[0] == "==" || x.ops[0] == "!=")
	if equality && (is_none(x.xs[0]) || is_none(x.xs[1])) {
		return bool_t // decided while writing the Go code, when every type is known
	}
	hollow = hollow && equality
	for i, op := range x.ops {
		a, b := x.xs[i], x.xs[i+1]
		if is_none(a) || is_none(b) {
			fail(x.line, "none-use")
		}
		ta, tb := go_simple(strip(c.v.types[a])), go_simple(strip(c.v.types[b]))
		same := op == "==" || op == "!="
		if same && ta.kind == k_go && tb.kind == k_go {
			if tb.native.flows_into(ta.native) {
				tb = ta
			} else if ta.native.flows_into(tb.native) {
				ta = tb
			}
			if ta == tb && go_equal(ta.native) == "" {
				fail(x.line, "go-no-equal", ta)
			}
		}
		if same && (ta.kind == k_data) != (tb.kind == k_data) {
			other, t := b, tb
			if tb.kind == k_data {
				other, t = a, ta
			}
			if !plain(t) {
				fail(x.line, "never-equal", ta, tb)
			}
			c.v.wants[a], c.v.wants[b] = ta, tb
			c.v.wants[other] = data_t
			continue
		}
		t := ta
		if is_number(ta) && is_number(tb) {
			if decimals {
				t = float_t
			}
		} else if !unify(ta, tb) {
			if same {
				fail(x.line, "never-equal", ta, tb)
			}
			fail(x.line, "cant-compare", ta, tb)
		}
		if !same && !(ta.kind == k_go && go_order(ta.native) != "") {
			c.must(x.line, ta, "o", "no-order")
		}
		if hollow {
			t = maybe_of(t)
		}
		c.v.wants[a], c.v.wants[b] = t, t
	}
	return bool_t
}

func is_none(x expr) bool { _, ok := x.(*none_lit); return ok }

func (c *checker) contains(x *compare) {
	item, box := x.xs[0], strip(c.v.types[x.xs[1]])
	if p := go_plain(box); p != nil {
		box = p
	}
	c.v.wants[x.xs[1]] = box
	t := c.v.types[item]
	ok := true
	switch box.kind {
	case k_list, k_map:
		ok = c.fits(item, t, box.args[0])
	case k_text, k_data:
		ok = c.fits(item, t, text_t)
	case k_bytes:
		if ok = is_kind(strip(t), k_int); ok {
			c.fits(item, t, int_t)
		} else {
			ok = c.fits(item, t, bytes_t)
		}
	case k_var:
		fail(x.line, "unknown-yet")
	default:
		fail(x.line, "in-wrong", box)
	}
	if !ok {
		if box.kind == k_bytes {
			fail(x.line, "never-in", bytes_t, t)
		}
		if box.kind == k_list || box.kind == k_map {
			fail(x.line, "never-in", box.args[0], t)
		}
		fail(x.line, "never-in", text_t, t)
	}
}

func (c *checker) index(x *index_expr) *typ {
	t := c.bare(x.x, c.solid(x.x))
	if r, ok := x.i.(*range_expr); ok {
		c.value(r)
		if t.kind != k_list && t.kind != k_text && t.kind != k_bytes {
			fail(x.line, "index-on", t)
		}
		return t
	}
	i := c.bare(x.i, c.solid(x.i))
	switch t.kind {
	case k_list, k_text, k_bytes:
		if !unify(i, int_t) {
			fail(x.line, "index-kind", i)
		}
		if t.kind == k_bytes {
			return int_t
		}
		if t.kind == k_text {
			return text_t
		}
		return t.args[0]
	case k_map:
		if !c.fits(x.i, i, t.args[0]) {
			fail(x.line, "key-mix", t.args[0], i)
		}
		return t.args[1]
	case k_data:
		if !is_kind(i, k_int) && !unify(i, text_t) {
			fail(x.line, "index-kind", i)
		}
		return data_t
	case k_record:
		fail(x.line, "record-index")
	case k_var:
		fail(x.line, "unknown-yet")
	}
	fail(x.line, "index-on", t)
	return nil
}

func (c *checker) field(x *field_expr) *typ {
	if i := c.go_item(x); i != nil {
		return c.go_name(x, i)
	}
	if m, ok := x.x.(*name_expr); ok && modules[m.name] && !c.has_variable(m.name) {
		sigs := builtins[m.name+"."+x.name]
		if sigs == nil {
			c.unknown_in_module(x, m.name)
		}
		if !sigs[0].value {
			fail(x.line, "needs-parens", m.name+"."+x.name)
		}
		c.v.calls[x] = &call_info{sig: sigs[0], result: float_t}
		return float_t
	}
	if u := c.file_of(x.x); u != nil {
		return c.outside(x, u)
	}
	c.known_base(x.x)
	t := c.solid(x.x)
	switch t.kind {
	case k_record, k_var:
		return c.record_field(x, t)
	case k_go:
		return c.go_field(x, t)
	case k_data:
		return data_t
	case k_map:
		fail(x.line, "map-dot", x.name)
	}
	if builtins[x.name] != nil || c.file().fns[x.name] != nil || builtins[method_home(t)+"."+x.name] != nil {
		fail(x.line, "needs-parens", x.name)
	}
	fail(x.line, "field-on", t, x.name)
	return nil
}

// outside reads a name or a function of another file.
func (c *checker) outside(x *field_expr, u *unit) *typ {
	if f := u.prog.fns[x.name]; f != nil {
		return &typ{kind: k_fn, fn: f}
	}
	g := u.top.vars[x.name]
	if g == nil {
		if u.top.fn.locals[x.name] {
			fail(x.line, "used-before", u.name+"."+x.name)
		}
		c.unknown_in_file(x, u)
	}
	if c.v != c.top() {
		c.v.globals[g] = true
	} else if !c.ready(g) {
		fail(x.line, "used-before", u.name+"."+x.name)
	}
	g.shared = true
	c.v.names[x] = g
	return g.t
}

func (c *checker) unknown_in_file(x *field_expr, u *unit) {
	names := []string{}
	for _, f := range u.prog.order {
		names = append(names, f.name)
	}
	for n := range u.top.fn.locals {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if edits(n, x.name) <= 1+len(n)/3 {
			fail(x.line, "unknown-builtin", u.name+"."+x.name, u.name+"."+n)
		}
	}
	if len(names) == 0 {
		names = []string{"-"}
	}
	fail(x.line, "unknown-in-module", u.name+".geer", x.name, strings.Join(names, ", "))
}

// known_base explains a missing file when nothing else fits a name like helper in helper.run().
func (c *checker) known_base(x expr) {
	n, ok := x.(*name_expr)
	if !ok || c.has_variable(n.name) || c.file().fns[n.name] != nil || builtins[n.name] != nil || modules[n.name] || n.name == "print" || n.name == "write" {
		return
	}
	c.unknown_or(n.line, n.name, "no-file")
}

func (c *checker) unknown_in_module(x *field_expr, module string) {
	best, distance := "", 2+len(x.name)/3
	names := []string{}
	for n := range builtins {
		if strings.HasPrefix(n, module+".") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if d := edits(module+"."+x.name, n); d < distance {
			best, distance = n, d
		}
	}
	if best != "" {
		fail(x.line, "unknown-builtin", module+"."+x.name, best)
	}
	fail(x.line, "unknown-in-module", module, x.name, strings.ReplaceAll(strings.Join(names, ", "), module+".", ""))
}

// ---- calls ----

func (c *checker) call(x *call_expr) *typ {
	switch callee := x.callee.(type) {
	case *name_expr:
		name := callee.name
		if c.has_variable(name) {
			if v := c.v.vars[name]; v != nil && is_kind(v.t, k_fn) || c.v.vars[name] == nil && c.top().vars[name] != nil && is_kind(c.top().vars[name].t, k_fn) {
				return c.user_call(x, real(c.value(callee)).fn, x.args)
			}
			if c.file().fns[name] == nil && builtins[name] == nil && name != "print" && name != "write" {
				if u := c.go_kept(callee); u != nil {
					return c.go_function(x, u)
				}
				fail(x.line, "not-a-function", name, c.value(callee))
			}
		}
		if f := c.file().fns[name]; f != nil {
			return c.user_call(x, f, x.args)
		}
		if name == "print" || name == "write" {
			for _, a := range x.args {
				c.value(a)
			}
			c.v.calls[x] = &call_info{sig: &signature{name: name, effect: true, result: "none"}, args: x.args, result: none_t}
			return none_t
		}
		if sigs := builtins[name]; sigs != nil {
			return c.builtin_call(x, sigs, x.args)
		}
		if name == "range" {
			explain_range(callee.line, x.args)
		}
		c.unknown(callee.line, name)
	case *field_expr:
		if i := c.go_item(callee); i != nil {
			return c.go_call(x, i, nil)
		}
		if m, ok := callee.x.(*name_expr); ok && modules[m.name] && !c.has_variable(m.name) {
			sigs := builtins[m.name+"."+callee.name]
			if sigs == nil {
				c.unknown_in_module(callee, m.name)
			}
			if sigs[0].value {
				fail(x.line, "no-parens", sigs[0].name)
			}
			return c.builtin_call(x, sigs, x.args)
		}
		if u := c.file_of(callee.x); u != nil {
			t := c.outside(callee, u)
			if !is_kind(t, k_fn) {
				fail(x.line, "no-parens", u.name+"."+callee.name)
			}
			return c.user_call(x, real(t).fn, x.args)
		}
		c.known_base(callee.x)
		// value.name(...) is the same as name(value, ...)
		args := append([]expr{callee.x}, x.args...)
		t := strip(c.value(callee.x))
		if t.kind == k_go { // its own methods win, and they can't be mixed up: Go starts them with a big letter
			if owner := t.native.item(); owner != nil && owner.members[callee.name] != nil {
				i := c.go_member(callee.line, c.solid(callee.x), callee.name)
				if strings.Contains(i.flags, "p") && t.native.kind != f_pointer && !keeps_place(callee.x) {
					fail(callee.line, "go-keep-first", i.full())
				}
				return c.go_call(x, i, callee.x)
			}
			if c.file().fns[callee.name] == nil && builtins[callee.name] == nil {
				c.go_member(callee.line, t, callee.name)
			}
		}
		if n := t.field(callee.name); t.kind == k_record && n >= 0 && c.file().fns[callee.name] == nil {
			if is_kind(t.args[n], k_fn) {
				fn := real(c.value(callee)).fn
				result := c.user_call(x, fn, x.args)
				c.v.calls[x].field = callee
				return result
			}
			if u := c.go_kept(callee); u != nil {
				return c.go_function(x, u)
			}
		}
		own_first := is_handle(t) && builtins[method_home(t)+"."+callee.name] != nil
		if f := c.file().fns[callee.name]; f != nil && !own_first {
			return c.user_call(x, f, args)
		}
		if own := builtins[method_home(t)+"."+callee.name]; own != nil {
			return c.builtin_call(x, own, args)
		}
		if sigs := builtins[callee.name]; sigs != nil {
			return c.builtin_call(x, sigs, args)
		}
		if t.kind == k_float || t.kind == k_int || t.kind == k_list {
			if sigs := builtins["text."+callee.name]; sigs != nil && could_match(t, read_type(sigs[0].params[0], map[string]*typ{}), "") {
				return c.builtin_call(x, sigs, args)
			}
		}
		if hint, ok := python_methods[callee.name]; ok {
			fail(callee.line, "foreign", callee.name, hint)
		}
		if home := method_home(t); home != "" {
			c.unknown_in_module(&field_expr{callee.spot, callee.x, callee.name}, home)
		}
		c.unknown(callee.line, callee.name)
	}
	t := c.value(x.callee)
	if is_kind(t, k_fn) {
		return c.user_call(x, real(t).fn, x.args)
	}
	if u := c.go_kept(x.callee); u != nil {
		return c.go_function(x, u)
	}
	fail(x.line, "not-a-function", "()", t)
	return nil
}

var python_methods = map[string]string{
	"strip": "trim", "push": "append", "add": "append", "extend": "+", "startswith": "starts_with", "endswith": "ends_with",
	"index": "find", "length": "len", "size": "len", "contains": "in", "has": "in", "includes": "in", "items": "for key, value in",
	"get": "ages[\"x\"] or 0", "format": "{ }", "sorted": "sort", "splitlines": "lines", "capitalize": "title",
}

func (c *checker) user_call(x *call_expr, f *fn_decl, args []expr) *typ {
	need := 0
	for _, d := range f.defaults {
		if d == nil {
			need++
		}
	}
	if need < len(f.params) && (len(args) < need || len(args) > len(f.params)) {
		fail(x.line, "arg-range", f.name, need, len(f.params), len(args))
	}
	args = args[:len(args):len(args)]
	for i := len(args); i < len(f.params) && f.defaults[i] != nil; i++ {
		args = append(args, copy_literal(f.defaults[i]))
	}
	types := make([]*typ, len(args))
	for i, a := range args {
		types[i] = c.value(a)
	}
	target := c.call_function(f, types, args, x.line)
	c.v.calls[x] = &call_info{target: target, args: args, result: target.result}
	return target.result
}

func (c *checker) builtin_call(x *call_expr, sigs []*signature, args []expr) *typ {
	types := make([]*typ, len(args))
	for i, a := range args {
		if l, ok := a.(*lambda_lit); ok && takes_function(sigs, i) {
			types[i] = &typ{kind: k_fn, lambda: l}
			c.v.types[l] = types[i]
			continue
		}
		types[i] = c.value(a)
	}
	if strings.HasPrefix(sigs[0].name, "regex.") && len(args) > 1 {
		if t, ok := args[1].(*text_lit); ok && !t.raw {
			for _, p := range t.parts {
				if n, ok := p.x.(*int_lit); ok { // [0-9]{3} would quietly become [0-9]3
					fail(t.line, "pattern-braces", n.value)
				}
			}
		}
	}
	counted, bad := 0, 0
	var want *typ
	for _, sig := range sigs {
		if len(sig.params) != len(args) {
			continue
		}
		counted++
		vars := map[string]*typ{}
		params := make([]*typ, len(args))
		fine := true
		for i, p := range sig.params {
			params[i] = read_type(p, vars)
			if !could_match(types[i], params[i], p) || is_kind(types[i], k_var) && len(p) > 1 && takes_anything(sigs, i) {
				if want == nil || i > bad {
					want, bad = params[i], i
				}
				fine = false
				break
			}
		}
		if fine {
			if changes_first[sig.name] && len(args) > 0 && c.from_go(args[0], strip(types[0])) {
				fail(x.line, "go-copy")
			}
			return c.use_signature(x, sig, params, vars, types, args)
		}
	}
	name := short_name(sigs[0].name)
	if counted == 0 {
		fail(x.line, "builtin-count", name, usage(sigs))
	}
	if real(want).kind == k_var || counted > 1 && bad == 0 {
		fail(x.line, "builtin-wrong", name, types[bad])
	}
	if is_kind(want, k_text) {
		fail(x.line, "wants-text", name, types[bad])
	}
	if is_kind(want, k_int) && is_kind(types[bad], k_float) {
		fail(x.line, "wants-whole", name)
	}
	if real(want).kind == k_callback {
		fail(x.line, "wants-function", name, types[bad])
	}
	fail(x.line, "bad-arg", name, want, types[bad])
	return nil
}

func takes_function(sigs []*signature, i int) bool {
	for _, s := range sigs {
		if i < len(s.params) && strings.HasPrefix(s.params[i], "fn(") {
			return true
		}
	}
	return false
}

// takes_anything says if some form of a built-in accepts every kind of value there.
func takes_anything(sigs []*signature, i int) bool {
	for _, s := range sigs {
		if i < len(s.params) && s.params[i] == "a" {
			return true
		}
	}
	return false
}

func (c *checker) use_signature(x *call_expr, sig *signature, params []*typ, vars map[string]*typ, types []*typ, args []expr) *typ {
	info := &call_info{sig: sig, args: args, backs: map[int]*version{}}
	if o := vars["o"]; o != nil { // min(1, 2.5) compares decimals
		for i, p := range sig.params {
			if p == "o" && is_kind(go_simple(strip(types[i])), k_float) {
				o.link = float_t
				break
			}
			if t := strip(types[i]); p == "o" && t.kind == k_go {
				unify(o, go_plain(t))
			} else if p == "o" && is_kind(types[i], k_maybe) {
				unify(o, strip(types[i]))
			}
		}
	}
	for i, want := range params {
		if want.kind != k_callback && !c.fits(args[i], types[i], want) {
			if strings.HasPrefix(sig.params[0], "list<") && i > 0 {
				fail(x.line, "list-mix", want, types[i])
			}
			fail(x.line, "bad-arg", short_name(sig.name), want, types[i])
		}
	}
	info.result = read_type(sig.result, vars)
	for i, want := range params { // functions last, when what they receive is known
		if want.kind != k_callback {
			continue
		}
		if l := real(types[i]).lambda; l != nil {
			result := want.args[len(want.args)-1]
			t := c.lambda(l, want.args[:len(want.args)-1], short_name(sig.name))
			nothing := is_kind(t, k_none)
			if nothing && !may_give_nothing[sig.name] || nothing && !unify(result, t) || !nothing && !c.fits(l.body, t, result) {
				fail(x.line, "callback-result", "fn", short_name(sig.name), result, t)
			}
			if nothing && sig.name == "together" {
				info.result = none_t
			}
			continue
		}
		f := real(types[i]).fn
		if f == nil {
			fail(x.line, "wants-function", short_name(sig.name), types[i])
		}
		inputs := want.args[:len(want.args)-1]
		back := c.call_function(f, append([]*typ{}, inputs...), nil, x.line)
		result := want.args[len(want.args)-1]
		nothing := is_kind(back.result, k_none)
		if nothing && !may_give_nothing[sig.name] || !unify(result, back.result) {
			fail(x.line, "callback-result", f.name, short_name(sig.name), result, back.result)
		}
		if nothing && sig.name == "together" {
			info.result = none_t
		}
		info.backs[i] = back
	}
	for letter, t := range vars {
		if letter == "o" {
			c.must(x.line, t, letter, "no-order")
		}
		if letter == "k" {
			c.must(x.line, t, letter, "key-kind")
		}
	}
	c.v.calls[x] = info
	return info.result
}

func short_name(name string) string { return name }

func usage(sigs []*signature) string {
	out := []string{}
	for _, s := range sigs {
		names := []string{}
		for _, p := range s.params {
			switch {
			case strings.HasPrefix(p, "list"):
				p = "list"
			case strings.HasPrefix(p, "map"):
				p = "map"
			case strings.HasPrefix(p, "fn("):
				p = "function"
			case p == "int" || p == "float":
				p = "number"
			case len(p) == 1:
				p = "value"
			}
			names = append(names, p)
		}
		u := s.name + "(" + strings.Join(names, ", ") + ")"
		if len(out) == 0 || out[len(out)-1] != u {
			out = append(out, u)
		}
	}
	return strings.Join(out, ", ")
}

// example_use shows how to keep a result: xs = xs.sort()
func example_use(call *call_expr, info *call_info) string {
	name := info.sig.name
	if f, ok := call.callee.(*field_expr); ok {
		if n, ok := f.x.(*name_expr); ok && !modules[n.name] {
			dots := "..."
			if len(call.args) == 0 {
				dots = ""
			}
			return n.name + " = " + n.name + "." + f.name + "(" + dots + ")"
		}
	}
	if len(call.args) > 0 {
		if n, ok := call.args[0].(*name_expr); ok {
			return n.name + " = " + name + "(" + n.name + ")"
		}
	}
	return "result = " + name + "(...)"
}

// ---- walking ----

func walk_block(body []stmt, f func(expr)) {
	for _, s := range body {
		switch s := s.(type) {
		case *assign_stmt:
			walk(s.target, f)
			walk(s.value, f)
		case *expr_stmt:
			walk(s.x, f)
		case *if_stmt:
			for i := range s.conds {
				walk(s.conds[i], f)
				walk_block(s.blocks[i], f)
			}
			walk_block(s.other, f)
		case *for_stmt:
			walk(s.over, f)
			walk(s.cond, f)
			walk_block(s.body, f)
		case *return_stmt:
			walk(s.value, f)
		}
	}
}

func walk(x expr, f func(expr)) {
	if x == nil {
		return
	}
	f(x)
	each := func(xs ...expr) {
		for _, x := range xs {
			walk(x, f)
		}
	}
	switch x := x.(type) {
	case *text_lit:
		for _, p := range x.parts {
			walk(p.x, f)
		}
	case *list_lit:
		each(x.items...)
	case *map_lit:
		each(x.keys...)
		each(x.values...)
	case *record_lit:
		each(x.values...)
	case *unary:
		each(x.x)
	case *binary:
		each(x.l, x.r)
	case *compare:
		each(x.xs...)
	case *range_expr:
		each(x.from, x.to)
	case *index_expr:
		each(x.x, x.i)
	case *field_expr:
		each(x.x)
	case *lambda_lit:
		each(x.body)
	case *call_expr:
		each(x.callee)
		each(x.args...)
	}
}
