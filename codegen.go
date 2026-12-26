package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type writer struct {
	c          *checker
	out        strings.Builder
	v          *version
	names      map[string]*version // equal versions share one Go function
	records    map[string]string
	structs    []string
	imports    map[string]bool
	go_imports map[string]string // packages of Go's library and their names in the code
	fixed      map[expr]string   // expressions already stored in a Go variable
	temps      int
	copies     map[*variable]string // names a background task took along when it started
}

// generate turns the checked program into one Go file.
func generate(c *checker) string {
	w := &writer{c: c, names: map[string]*version{}, records: map[string]string{}, imports: map[string]bool{}, go_imports: map[string]string{}, fixed: map[expr]string{}}
	var all []*version
	for i, v := range c.versions {
		key := v.fn.unit.name + "." + v.fn.name + "(" + w.go_types(v.params) + ")" + w.go_type(v.result)
		if old := w.names[key]; old != nil {
			v.go_name = old.go_name
			old.recurses = old.recurses || v.recurses
		} else {
			v.go_name = fmt.Sprintf("f%d_%s", i, v.fn.name)
			w.names[key] = v
			all = append(all, v)
		}
	}
	for _, v := range all {
		w.function(v)
	}
	body := w.out.String()
	var b strings.Builder
	b.WriteString("package main\n\nimport (\n\t\"geer/rt\"\n")
	var names []string
	for name := range w.imports {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if name != "math" {
			name = "geer/rt/" + name
		}
		b.WriteString("\t" + strconv.Quote(name) + "\n")
	}
	paths := []string{}
	for path := range w.go_imports {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		b.WriteString("\t" + w.go_imports[path] + " " + strconv.Quote(path) + "\n")
	}
	b.WriteString(")\n\n")
	b.WriteString(strings.Join(w.structs, "\n"))
	b.WriteString("\n" + body + "\nfunc main() {\n")
	if c.newest != nil {
		b.WriteString("\trt.UseGo()\n")
	}
	if c.std_out {
		b.WriteString("\trt.Direct = true\n")
	}
	if c.std_in {
		b.WriteString("\trt.ShareInput = true\n")
	}
	b.WriteString("\trt.Run(func() {\n")
	for _, u := range c.units {
		if len(u.prog.body) > 0 {
			b.WriteString("\t\t" + u.top.go_name + "()\n")
		}
	}
	b.WriteString("\t})\n}\n")
	return b.String()
}

func (w *writer) line(format string, args ...any) {
	fmt.Fprintf(&w.out, format+"\n", args...)
}

// mark ties the next Go line to a line of the .geer file, for messages while running.
func (w *writer) mark(line int) {
	w.line("//line %s.geer:%d", w.v.fn.unit.label(), line)
}

func (w *writer) go_types(ts []*typ) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = w.go_type(t)
	}
	return strings.Join(parts, ", ")
}

func (w *writer) go_type(t *typ) string {
	t = real(t)
	switch t.kind {
	case k_var:
		settle(t, map[*typ]bool{})
		return w.go_type(t)
	case k_int:
		return "int64"
	case k_float:
		return "float64"
	case k_bool:
		return "bool"
	case k_text:
		return "string"
	case k_bytes:
		return "rt.Bytes"
	case k_socket, k_server, k_udp:
		w.imports["net"] = true
		return map[type_kind]string{k_socket: "*net.Socket", k_server: "*net.Server", k_udp: "*net.Udp"}[t.kind]
	case k_request, k_reply, k_answer:
		w.imports["web"] = true
		return map[type_kind]string{k_request: "*web.Request", k_reply: "*web.Reply", k_answer: "*web.Result"}[t.kind]
	case k_go:
		return w.go_text(t.native, nil)
	case k_task:
		return "*rt.Task[" + w.go_type(t.args[0]) + "]"
	case k_data:
		return "rt.Data"
	case k_list:
		return "*rt.List[" + w.go_type(t.args[0]) + "]"
	case k_map:
		return "*rt.Map[" + w.go_type(t.args[0]) + ", " + w.go_type(t.args[1]) + "]"
	case k_maybe:
		return "rt.Maybe[" + w.go_type(t.args[0]) + "]"
	case k_record:
		return "*" + w.record(t)
	}
	return "struct{}"
}

func (w *writer) record(t *typ) string {
	settle(t, map[*typ]bool{})
	key := type_key(t)
	if name := w.records[key]; name != "" {
		return name
	}
	name := fmt.Sprintf("record%d", len(w.records)+1)
	w.records[key] = name
	var b strings.Builder
	fmt.Fprintf(&b, "type %s struct {\n", name)
	names, values, clones := []string{}, []string{}, ""
	for i, f := range t.fields {
		fmt.Fprintf(&b, "\tF_%s %s\n", f, w.go_type(t.args[i]))
		names = append(names, strconv.Quote(f))
		values = append(values, "r.F_"+f)
		clones += "\tc.F_" + f + " = rt.CopyIn(r.F_" + f + ", seen)\n"
	}
	fmt.Fprintf(&b, "}\n\nfunc (r *%s) Fields() ([]string, []any) {\n\treturn []string{%s}, []any{%s}\n}\n", name, strings.Join(names, ", "), strings.Join(values, ", "))
	fmt.Fprintf(&b, "\nfunc (r *%s) CloneIn(seen map[any]any) any {\n\tc := &%s{}\n\tseen[r] = c\n%s\treturn c\n}\n", name, name, clones)
	w.structs = append(w.structs, b.String())
	return name
}

func (w *writer) function(v *version) {
	w.v = v
	top := v == v.fn.unit.top
	if top {
		for _, n := range v.order {
			if n.shared {
				w.line("var %s %s", n.go_name, w.go_type(n.t))
			}
		}
		w.line("\nfunc %s() {", v.go_name)
	} else {
		inputs := []string{}
		for i, p := range v.fn.params {
			inputs = append(inputs, "p_"+p+" "+w.go_type(v.params[i]))
		}
		result := ""
		if !is_kind(v.result, k_none) {
			result = " " + w.go_type(v.result)
		}
		w.line("")
		w.mark(v.fn.line)
		w.line("func %s(%s)%s {", v.go_name, strings.Join(inputs, ", "), result)
		if v.recurses {
			w.line("rt.Enter()")
		}
	}
	for i, n := range v.order {
		if n.shared {
			continue
		}
		if i < len(v.params) { // the inputs come first
			w.line("var %s %s = %s", n.go_name, w.go_type(n.t), w.convert("p_"+n.name, v.params[i], n.t, n.name))
		} else {
			w.line("var %s %s", n.go_name, w.go_type(n.t))
		}
		w.line("_ = %s", n.go_name)
	}
	w.block(v.fn.body)
	if !top {
		if is_kind(v.result, k_none) {
			if v.recurses {
				w.line("rt.Leave()")
			}
		} else {
			w.line("panic(\"unreachable\")")
		}
	}
	w.line("}")
}

// convert makes a value of one type fit another. The name is for the message when it is none.
func (w *writer) convert(code string, from, to *typ, name string) string {
	from, to = real(from), real(to)
	switch {
	case from.kind == k_maybe && to.kind != k_maybe:
		return w.convert(code+".Must("+strconv.Quote(name)+")", from.args[0], to, name)
	case from.kind != k_maybe && to.kind == k_maybe:
		if inner := real(to.args[0]); inner.kind == k_go && inner.native.can_be_nil() { // nil is none
			return "func(v " + w.go_type(inner) + ") " + w.go_type(to) + " { return " + w.go_type(to) + "{V: v, Has: v != nil} }(" + w.convert(code, from, inner, name) + ")"
		}
		return w.go_type(to) + "{V: " + w.convert(code, from, to.args[0], name) + ", Has: true}"
	case from.kind == k_maybe && is_kind(from.args[0], k_int) && is_kind(to.args[0], k_float):
		return "rt.MaybeFloat(" + code + ")"
	case to.kind == k_go:
		return w.to_go(code, from, to.native, nil)
	case from.kind == k_go && to.kind != k_data && to.kind != k_none:
		return w.convert(w.go_plain_code(code, from), go_plain(from), to, name)
	case from.kind == k_int && to.kind == k_float:
		return "float64(" + code + ")"
	case from.kind != k_data && to.kind == k_data:
		return "rt.Data{V: " + code + "}"
	}
	return code
}

// spell writes a name like node.next back for messages. Anything longer is left out.
func spell(x expr) string {
	switch x := x.(type) {
	case *name_expr:
		return x.name
	case *field_expr:
		if s := spell(x.x); s != "" {
			return s + "." + x.name
		}
	}
	return ""
}

func (w *writer) temp() string {
	w.temps++
	return fmt.Sprintf("t%d", w.temps)
}

func (w *writer) block(body []stmt) {
	for _, s := range body {
		w.mark(s.at())
		w.statement(s)
	}
}

func (w *writer) statement(s stmt) {
	switch s := s.(type) {
	case *assign_stmt:
		w.assign(s)
	case *expr_stmt:
		code := w.x(s.x)
		if is_kind(w.v.types[s.x], k_none) {
			w.line("%s", code)
		} else {
			w.line("_ = %s", code)
		}
	case *if_stmt:
		for i, cond := range s.conds {
			if i > 0 {
				w.line("} else {")
				w.mark(cond.at())
			}
			w.line("if %s {", w.x(cond))
			w.block(s.blocks[i])
		}
		if len(s.other) > 0 {
			w.line("} else {")
			w.block(s.other)
		}
		w.line("%s", strings.Repeat("}", len(s.conds)))
	case *for_stmt:
		w.loop(s)
	case *break_stmt:
		w.line("break")
	case *continue_stmt:
		w.line("continue")
	case *return_stmt:
		if s.value == nil {
			if w.v.recurses {
				w.line("rt.Leave()")
			}
			w.line("return")
			return
		}
		code := w.convert(w.x(s.value), w.now(s.value), w.v.result, spell(s.value))
		if w.v.recurses {
			t := w.temp()
			w.line("{ %s := %s; rt.Leave(); return %s }", t, code, t)
			return
		}
		w.line("return %s", code)
	}
}

// now is the type an expression has after its conversions.
func (w *writer) now(x expr) *typ {
	if t := w.v.wants[x]; t != nil {
		return t
	}
	return w.v.types[x]
}

func (w *writer) loop(s *for_stmt) {
	if s.over == nil {
		cond := ""
		if s.cond != nil {
			cond = w.x(s.cond) + " "
		}
		w.line("for %s{", cond)
		w.block(s.body)
		w.line("}")
		return
	}
	set := func(v *variable, code string, t *typ) {
		w.line("%s = %s", v.go_name, w.convert(code, t, v.t, v.name))
	}
	names := w.v.walks[s]
	t := strip(w.now(s.over))
	i, all := w.temp(), w.temp()
	last := names[len(names)-1]
	if r, ok := s.over.(*range_expr); ok && len(s.names) == 1 {
		w.line("for %s, %s := %s, %s; %s <= %s; %s++ {", i, all, w.x(r.from), w.x(r.to), i, all, i)
		set(last, i, int_t)
	} else {
		switch t.kind {
		case k_text:
			n := w.temp()
			w.line("%s := int64(-1)", n)
			w.line("_ = %s", n)
			w.line("for _, %s := range %s {", i, w.x(s.over))
			w.line("%s++", n)
			if len(s.names) == 2 {
				set(names[0], n, int_t)
			}
			set(last, "string("+i+")", text_t)
		case k_bytes:
			w.line("for %s, %s := range []byte(%s) {", i, all, w.x(s.over))
			w.line("_ = %s", i)
			if len(s.names) == 2 {
				set(names[0], "int64("+i+")", int_t)
			}
			set(last, "int64("+all+")", int_t)
		case k_server: // for client in server: waits for one visitor after another
			w.line("%s := %s", all, w.x(s.over))
			w.line("for %s := int64(0); ; %s++ {", i, i)
			if len(s.names) == 2 {
				set(names[0], i, int_t)
			}
			set(last, all+".Accept()", socket_t)
		case k_map:
			w.line("%s := %s", all, w.x(s.over))
			w.line("for _, %s := range rt.Keys(%s).V {", i, all)
			w.line("if !%s.Has(%s) { continue }", all, i)
			if len(s.names) == 2 {
				set(names[0], i, t.args[0])
				set(last, all+".Get("+i+")", t.args[1])
			} else {
				set(last, i, t.args[0])
			}
		default:
			code, item := w.x(s.over), data_t
			if t.kind == k_data {
				code += ".Items()"
			} else {
				item = t.args[0]
			}
			w.line("for %s, %s := 0, %s; %s < len(%s.V); %s++ {", i, all, code, i, all, i)
			if len(s.names) == 2 {
				set(names[0], "int64("+i+")", int_t)
			}
			set(last, all+".V["+i+"]", item)
		}
	}
	w.block(s.body)
	w.line("}")
}

func (w *writer) assign(s *assign_stmt) {
	switch target := s.target.(type) {
	case *name_expr:
		w.line("%s = %s", w.v.names[target].go_name, w.grown(s))
	case *index_expr:
		box, spot := w.temp(), w.temp()
		w.line("{")
		w.line("%s := %s", box, w.x(target.x))
		w.line("%s := %s", spot, w.x(target.i))
		if s.aug {
			w.fixed[target.x], w.fixed[target.i] = box, spot
		}
		set := "Set"
		if is_kind(strip(w.v.types[target.x]), k_map) {
			set = "Put"
		}
		w.line("%s.%s(%s, %s)", box, set, spot, w.grown(s))
		delete(w.fixed, target.x)
		delete(w.fixed, target.i)
		w.line("}")
	case *field_expr:
		box := w.temp()
		w.line("{")
		w.line("%s := %s", box, w.x(target.x))
		if s.aug {
			w.fixed[target.x] = box
		}
		if info := w.v.calls[target]; info != nil && info.native != nil {
			w.line("%s.%s = %s", box, target.name, w.go_arg(info.native, info.native.args[0]))
		} else {
			w.line("%s.F_%s = %s", box, target.name, w.grown(s))
		}
		delete(w.fixed, target.x)
		w.line("}")
	}
}

// grown is the new value of an assignment. A text that gets longer round by round keeps
// some room at its end, so s += "x" doesn't copy all of s every time.
func (w *writer) grown(s *assign_stmt) string {
	is_text := func(x expr) bool {
		k := real(w.v.types[x]).kind
		return (k == k_text || k == k_bytes) && real(w.now(x)).kind == k
	}
	var longer func(x expr) string
	longer = func(x expr) string {
		if !is_text(x) {
			return ""
		}
		switch x := x.(type) {
		case *name_expr:
			if target, ok := s.target.(*name_expr); ok && w.v.names[x] == w.v.names[target] {
				return w.x(x)
			}
		case *binary:
			if x.op != "+" {
				return ""
			}
			left := longer(x.l)
			if left == "" && s.aug && expr(x) == s.value && is_text(x.l) {
				left = w.x(x.l)
			}
			if left != "" {
				return "rt.Extend(" + left + ", " + w.x(x.r) + ")"
			}
		}
		return ""
	}
	if _, bare := s.value.(*name_expr); !bare {
		if code := longer(s.value); code != "" {
			return code
		}
	}
	return w.x(s.value)
}

// x writes an expression, converted to the type its surroundings need.
func (w *writer) x(x expr) string {
	if code, ok := w.fixed[x]; ok {
		return code
	}
	if to := real(w.now(x)); is_none(x) && to.kind == k_go {
		return "nil"
	}
	return w.convert(w.plain(x), w.v.types[x], w.now(x), spell(x))
}

func (w *writer) list(xs []expr) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = w.x(x)
	}
	return strings.Join(parts, ", ")
}

func (w *writer) plain(x expr) string {
	t := w.v.types[x]
	switch x := x.(type) {
	case *int_lit:
		return fmt.Sprintf("int64(%d)", x.value)
	case *float_lit:
		if math.IsInf(x.value, 0) {
			return "math.Inf(1)"
		}
		return "float64(" + strconv.FormatFloat(x.value, 'g', -1, 64) + ")"
	case *bool_lit:
		return strconv.FormatBool(x.value)
	case *none_lit:
		return w.go_type(t) + "{}"
	case *text_lit:
		parts := []string{}
		for _, p := range x.parts {
			switch {
			case p.x == nil:
				parts = append(parts, strconv.Quote(p.text))
			case is_kind(w.now(p.x), k_text):
				parts = append(parts, w.x(p.x))
			default:
				parts = append(parts, "rt.Show("+w.x(p.x)+")")
			}
		}
		if len(parts) == 0 {
			return `""`
		}
		if len(parts) == 1 {
			return parts[0]
		}
		return "(" + strings.Join(parts, " + ") + ")"
	case *name_expr:
		if is_kind(t, k_fn) {
			return "struct{}{}"
		}
		return w.name(w.v.names[x])
	case *list_lit:
		return "rt.NewList[" + w.go_type(real(t).args[0]) + "](" + w.list(x.items) + ")"
	case *map_lit:
		r := real(t)
		code := "rt.NewMap[" + w.go_type(r.args[0]) + ", " + w.go_type(r.args[1]) + "]()"
		for i := range x.keys {
			code += ".With(" + w.x(x.keys[i]) + ", " + w.x(x.values[i]) + ")"
		}
		return code
	case *record_lit:
		parts := []string{}
		for i, name := range x.names {
			parts = append(parts, "F_"+name+": "+w.x(x.values[i]))
		}
		return "&" + w.record(real(t)) + "{" + strings.Join(parts, ", ") + "}"
	case *range_expr:
		return "rt.Range(" + w.x(x.from) + ", " + w.x(x.to) + ")"
	case *unary:
		if x.op == "not" {
			return "!(" + w.x(x.x) + ")"
		}
		if x.op == "~" {
			return "(^" + w.x(x.x) + ")"
		}
		if is_kind(t, k_int) {
			return "rt.Neg(" + w.x(x.x) + ")"
		}
		return "(-" + w.x(x.x) + ")"
	case *binary:
		return w.binary(x)
	case *compare:
		return w.compare(x)
	case *index_expr:
		return w.index(x)
	case *field_expr:
		if info := w.v.calls[x]; info != nil && info.native != nil {
			return w.go_code(info.native)
		}
		if info := w.v.calls[x]; info != nil {
			w.imports["math"] = true
			return info.sig.code
		}
		if is_kind(t, k_fn) {
			return "struct{}{}"
		}
		if g := w.v.names[x]; g != nil {
			return w.name(g)
		}
		if is_kind(strip(w.v.types[x.x]), k_data) {
			return w.x(x.x) + ".Key(" + strconv.Quote(x.name) + ")"
		}
		return w.x(x.x) + ".F_" + x.name
	case *call_expr:
		return w.call(x)
	}
	panic("unknown expression")
}

func (w *writer) binary(x *binary) string {
	switch x.op {
	case "and":
		return "(" + w.x(x.l) + " && " + w.x(x.r) + ")"
	case "or":
		return w.or(x)
	}
	l, r := w.x(x.l), w.x(x.r)
	pair := "(" + l + ", " + r + ")"
	switch real(w.v.types[x]).kind {
	case k_text, k_bytes:
		if x.op == "*" {
			return "rt.RepeatText" + pair
		}
		return "(" + l + " + " + r + ")"
	case k_list:
		if x.op == "*" {
			return "rt.RepeatList" + pair
		}
		return "rt.Concat" + pair
	case k_int:
		if strings.Contains("&|^", x.op) {
			return "(" + l + " " + x.op + " " + r + ")"
		}
		return map[string]string{"<<": "rt.Shl", ">>": "rt.Shr", "+": "rt.Add", "-": "rt.Sub", "*": "rt.Mul", "//": "rt.FloorDiv", "%": "rt.Mod", "**": "rt.Pow"}[x.op] + pair
	}
	switch x.op {
	case "/":
		return "rt.Div" + pair
	case "//":
		return "rt.FloorDivF" + pair
	case "%":
		return "rt.ModF" + pair
	case "**":
		return "rt.PowF" + pair
	}
	return "(" + l + " " + x.op + " " + r + ")"
}

func (w *writer) or(x *binary) string {
	how := w.v.catches[x]
	if how == "logic" {
		return "(" + w.x(x.l) + " || " + w.x(x.r) + ")"
	}
	if how == "do" {
		r := w.x(x.r)
		if !is_kind(w.v.types[x.r], k_none) {
			r = "_ = " + r
		}
		l := w.x(x.l)
		if !is_kind(w.v.types[x.l], k_none) {
			l = "_ = " + l
		}
		return "rt.OrDo(func() { " + l + " }, func() { " + r + " })"
	}
	if how == "chain" {
		t, v := w.go_type(w.now(x.l)), w.temp()
		return "rt.Or(func() " + t + " { " + v + " := " + w.x(x.l) + "; " + v + ".Must(\"\"); return " + v + " }, func() " + t + " { return " + w.x(x.r) + " })"
	}
	if n, ok := x.l.(*name_expr); ok && how == "value" && simple(x.r) && type_key(w.v.types[n]) == type_key(maybe_of(w.now(x.l))) {
		return w.name(w.v.names[n]) + ".Or(" + w.x(x.r) + ")"
	}
	// ages["x"] or 0 is common enough to get a fast path
	if i, ok := x.l.(*index_expr); ok && is_kind(w.now(i.x), k_map) && type_key(w.now(x.l)) == type_key(w.v.types[x.l]) && !can_fail(x.r) && simple(x.r) && simple(i.x) && simple(i.i) {
		return w.x(i.x) + ".GetOr(" + w.x(i.i) + ", " + w.x(x.r) + ")"
	}
	t := w.go_type(w.now(x.l))
	code := "rt.Or(func() " + t + " { return " + w.x(x.l) + " }, func() " + t + " { return " + w.x(x.r) + " })"
	if how == "maybe" {
		return "(rt.Or(func() bool { return " + w.x(x.l) + " }, func() bool { return false }) || " + w.x(x.r) + ")"
	}
	return code
}

func simple(x expr) bool {
	switch x := x.(type) {
	case *name_expr, *int_lit, *float_lit, *bool_lit:
		return true
	case *text_lit:
		return len(x.parts) == 0 || len(x.parts) == 1 && x.parts[0].x == nil
	}
	return false
}

func (w *writer) compare(x *compare) string {
	if len(x.ops) == 1 && (is_none(x.xs[0]) || is_none(x.xs[1])) && (x.ops[0] == "==" || x.ops[0] == "!=") {
		not := ""
		if x.ops[0] == "!=" {
			not = "!"
		}
		other := x.xs[0]
		if is_none(other) {
			other = x.xs[1]
		}
		if t := real(w.now(other)); t.kind == k_go && t.native.can_be_nil() {
			return not + "(" + w.x(other) + " == nil)"
		}
		return not + "rt.IsNone(" + w.x(other) + ")"
	}
	if len(x.ops) == 1 {
		return w.pair(x.ops[0], x.xs[0], x.xs[1], w.x(x.xs[0]), w.x(x.xs[1]))
	}
	// 0 < f(x) < 10 must run f only once
	code := "func() bool { "
	names := []string{}
	for i, e := range x.xs {
		t := w.temp()
		names = append(names, t)
		code += t + " := " + w.x(e) + "; "
		if i > 0 {
			code += "if !" + w.pair(x.ops[i-1], x.xs[i-1], e, names[i-1], t) + " { return false }; "
		}
	}
	return code + "return true }()"
}

func (w *writer) pair(op string, a, b expr, l, r string) string {
	t := real(w.now(a))
	switch op {
	case "in", "not in":
		code := ""
		if rg, ok := b.(*range_expr); ok && simple(a) && simple(rg.from) {
			code = "(" + w.x(rg.from) + " <= " + l + " && " + l + " <= " + w.x(rg.to) + ")"
		} else {
			switch real(w.now(b)).kind {
			case k_text:
				code = "rt.ContainsText(" + r + ", " + l + ")"
			case k_bytes:
				if t.kind == k_int {
					code = "rt.HasByte(" + r + ", " + l + ")"
				} else {
					code = "rt.ContainsText(string(" + r + "), string(" + l + "))"
				}
			case k_list:
				code = "rt.Contains(" + r + ", " + l + ")"
			default:
				code = r + ".Has(" + l + ")"
			}
		}
		if op == "not in" {
			return "!" + code
		}
		return code
	case "==", "!=":
		if by := ""; t.kind == k_go {
			if by = go_equal(t.native); by == "Equal" {
				return not_if(op) + "(" + l + ").Equal(" + r + ")"
			} else if by != "plain" {
				return "((" + l + ")." + by + "(" + r + ") " + op + " 0)"
			}
		}
		if t.kind == k_list || t.kind == k_map || t.kind == k_record || t.kind == k_data || t.kind == k_maybe {
			code := "rt.Eq(" + l + ", " + r + ")"
			if op == "!=" {
				return "!" + code
			}
			return code
		}
	}
	if t.kind == k_go && op != "==" && op != "!=" && go_order(t.native) != "" {
		return "((" + l + ")." + go_order(t.native) + "(" + r + ") " + op + " 0)"
	}
	return "(" + l + " " + op + " " + r + ")"
}

func not_if(op string) string {
	if op == "!=" {
		return "!"
	}
	return ""
}

func (w *writer) index(x *index_expr) string {
	t := real(w.now(x.x))
	box := w.x(x.x)
	if r, ok := x.i.(*range_expr); ok {
		f := "rt.Slice"
		if t.kind == k_text {
			f = "rt.TextSlice"
		} else if t.kind == k_bytes {
			f = "rt.BytesSlice"
		}
		return f + "(" + box + ", " + w.x(r.from) + ", " + w.x(r.to) + ")"
	}
	i := w.x(x.i)
	switch t.kind {
	case k_text:
		return "rt.TextAt(" + box + ", " + i + ")"
	case k_bytes:
		return "rt.ByteAt(" + box + ", " + i + ")"
	case k_map:
		return box + ".Get(" + i + ")"
	case k_data:
		if is_kind(w.now(x.i), k_text) {
			return box + ".Key(" + i + ")"
		}
	}
	return box + ".At(" + i + ")"
}

func (w *writer) call(x *call_expr) string {
	info := w.v.calls[x]
	if info.native != nil {
		return w.go_code(info.native)
	}
	if info.target != nil {
		parts := []string{}
		for i, a := range info.args {
			parts = append(parts, w.convert(w.x(a), w.now(a), info.target.params[i], spell(a)))
		}
		call := info.target.go_name + "(" + strings.Join(parts, ", ") + ")"
		if field := info.field; field != nil {
			// The function is known at compile time, but reading the record
			// must still happen before evaluating the function's arguments.
			read := "_ = (" + w.x(field.x) + ").F_" + field.name + "; "
			if is_kind(info.result, k_none) {
				return "func() { " + read + call + " }()"
			}
			return "func() " + w.go_type(info.result) + " { " + read + "return " + call + " }()"
		}
		return call
	}
	switch info.sig.name {
	case "print":
		return "rt.Print(" + w.list(info.args) + ")"
	case "write":
		return "rt.Write(" + w.list(info.args) + ")"
	}
	if info.sig.package_ != "" {
		w.imports[info.sig.package_] = true
	}
	code := info.sig.code
	if strings.Contains(code, "$R") {
		result := w.go_type(info.result)
		code = strings.ReplaceAll(code, "$R", result)
	}
	var b strings.Builder
	for i := 0; i < len(code); i++ {
		if code[i] == '$' && i+1 < len(code) && code[i+1] >= '1' && code[i+1] <= '9' {
			n := int(code[i+1] - '1')
			if l, ok := info.args[n].(*lambda_lit); ok {
				b.WriteString(w.lambda(l, info.sig.name))
			} else if back := info.backs[n]; back != nil {
				b.WriteString(w.callback(back, info.sig.name))
			} else {
				b.WriteString(w.x(info.args[n]))
			}
			i++
			continue
		}
		b.WriteByte(code[i])
	}
	return b.String()
}

// callback writes a function handed to a built-in. One that gives nothing back is
// wrapped where the engine wants a result.
func (w *writer) callback(v *version, user string) string {
	if !is_kind(v.result, k_none) && user != "server.serve" || is_kind(v.result, k_none) && user == "server.serve" {
		return v.go_name
	}
	inputs, names := []string{}, []string{}
	for i, p := range v.params {
		name := "a" + strconv.Itoa(i)
		inputs = append(inputs, name+" "+w.go_type(p))
		names = append(names, name)
	}
	call := v.go_name + "(" + strings.Join(names, ", ") + ")"
	if user == "server.serve" {
		return "func(" + strings.Join(inputs, ", ") + ") { _ = " + call + " }"
	}
	return "func(" + strings.Join(inputs, ", ") + ") struct{} { " + call + "; return struct{}{} }"
}

func (w *writer) name(v *variable) string {
	if code, ok := w.copies[v]; ok {
		return code
	}
	return v.go_name
}

// lambda writes a function without a name as a Go closure. A background task runs later,
// so it gets its own copy of every outer name, with the value from when it was started.
func (w *writer) lambda(l *lambda_lit, user string) string {
	own := map[*variable]bool{}
	inputs := []string{}
	for _, v := range w.v.lambdas[l] {
		own[v] = true
		inputs = append(inputs, v.go_name+" "+w.go_type(v.t))
	}
	old := w.copies
	taken := ""
	if user == "start" {
		w.copies = map[*variable]string{}
		walk(l.body, func(x expr) {
			if inner, ok := x.(*lambda_lit); ok {
				for _, v := range w.v.lambdas[inner] {
					own[v] = true
				}
			}
		})
		walk(l.body, func(x expr) {
			if v := w.v.names[x]; v != nil && !own[v] && w.copies[v] == "" {
				t, from := w.temp(), v.go_name
				if code, ok := old[v]; ok {
					from = code
				}
				taken += t + " := " + from + "; "
				w.copies[v] = t
			}
		})
	}
	body := w.x(l.body)
	w.copies = old
	head := "func(" + strings.Join(inputs, ", ") + ")"
	nothing := is_kind(w.v.types[l.body], k_none)
	code := ""
	switch {
	case user == "server.serve" && nothing:
		code = head + " { " + body + " }"
	case user == "server.serve":
		code = head + " { _ = " + body + " }"
	case nothing:
		code = head + " struct{} { " + body + "; return struct{}{} }"
	default:
		code = head + " " + w.go_type(w.now(l.body)) + " { return " + body + " }"
	}
	if taken != "" {
		kind := strings.TrimSuffix(strings.SplitN(code, "{ ", 2)[0], " ")
		if nothing {
			kind = head + " struct{}"
		}
		return "func() " + kind + " { " + taken + "return " + code + " }()"
	}
	return code
}
