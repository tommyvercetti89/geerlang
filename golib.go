package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"sort"
	"strconv"
	"strings"
)

// golib.gz lists what Geer can use of Go's standard library. `go run ./bridge` writes it.
//
//go:embed golib.gz
var golib_file []byte

type form_kind int

const (
	f_other form_kind = iota // channels, unnamed structs and the like: no way into Geer
	f_basic
	f_named
	f_pointer
	f_slice
	f_array
	f_map
	f_func
	f_letter // a type parameter
)

// go_form is a type of Go, read from its text in the list.
type go_form struct {
	kind    form_kind
	text    string
	name    string // int, net/url.URL, or the letter
	elem    *go_form
	key     *go_form
	args    []*go_form // iter.Seq[string]
	size    int
	inputs  []go_input
	results []go_input
	spread  bool // the last input is ...T
}

type go_input struct {
	name string
	form *go_form
}

// go_item is one thing a Go package offers, or one member of a type.
type go_item struct {
	kind       byte // F(unction) V(ariable) C(onstant) T(ype) A(lias) M(ethod) D(field)
	name       string
	home       *go_package
	owner      *go_item // the type of a member
	text       string   // its type as text
	flags      string
	writes     string
	since      int
	about      string
	members    map[string]*go_item
	order      []string
	by_value   map[string]bool // interfaces the type fits
	by_pointer map[string]bool
	form       *go_form
}

type go_package struct {
	path, name string
	flags      string
	about      string
	items      map[string]*go_item
	order      []string
}

type go_library struct {
	version  string
	packages map[string]*go_package
	short    map[string][]string // http: [net/http]
}

var golib_known *go_library

// golib reads the list the first time a program needs it.
func golib() *go_library {
	if golib_known != nil {
		return golib_known
	}
	z, err := gzip.NewReader(bytes.NewReader(golib_file))
	if err != nil {
		panic(err)
	}
	text, err := io.ReadAll(z)
	if err != nil {
		panic(err)
	}
	l := &go_library{packages: map[string]*go_package{}, short: map[string][]string{}}
	var home *go_package
	var owner *go_item
	set := func(s string) map[string]bool {
		out := map[string]bool{}
		for _, name := range strings.Fields(s) {
			out[name] = true
		}
		return out
	}
	number := func(s string) int { n, _ := strconv.Atoi(s); return n }
	for i, line := range strings.Split(string(text), "\n") {
		if i == 0 {
			l.version = line
			continue
		}
		cols := strings.Split(line, "\t")
		item := &go_item{kind: line_kind(line), home: home}
		switch item.kind {
		case 0:
			continue
		case 'P':
			home = &go_package{path: cols[1], name: cols[2], flags: cols[3], about: cols[4], items: map[string]*go_item{}}
			l.packages[home.path] = home
			continue
		case 'I':
			owner.by_value, owner.by_pointer = set(cols[1]), set(cols[2])
			continue
		case 'F', 'M':
			item.name, item.text, item.flags, item.writes, item.since, item.about = cols[1], "func"+cols[2], cols[3], cols[4], number(cols[5]), cols[6]
		case 'T':
			item.name, item.text, item.flags, item.since, item.about = cols[1], cols[2], cols[3], number(cols[4]), cols[5]
			item.members = map[string]*go_item{}
			owner = item
		default:
			item.name, item.text, item.since, item.about = cols[1], cols[2], number(cols[3]), cols[4]
		}
		if item.kind == 'M' || item.kind == 'D' {
			item.owner = owner
			owner.members[item.name] = item
			owner.order = append(owner.order, item.name)
			continue
		}
		home.items[item.name] = item
		home.order = append(home.order, item.name)
	}
	for path, p := range l.packages {
		if len(p.items) == 0 {
			delete(l.packages, path)
			continue
		}
		l.short[p.name] = append(l.short[p.name], path)
	}
	for name, paths := range l.short {
		sort.Strings(paths)
		// encoding/json/v2 and the like have to be asked for by their whole name,
		// unless that is all there is.
		plain := paths[:0:0]
		for _, p := range paths {
			if !strings.HasSuffix(p, "/v2") {
				plain = append(plain, p)
			}
		}
		if len(plain) == 1 {
			l.short[name] = plain
		}
	}
	golib_known = l
	return l
}

func line_kind(line string) byte {
	if len(line) < 1 {
		return 0
	}
	return line[0]
}

// find_type looks up a name like net/url.URL.
func (l *go_library) find_type(name string) *go_item {
	dot := strings.LastIndex(name, ".")
	if dot < 0 {
		return nil
	}
	p := l.packages[name[:dot]]
	if p == nil {
		return nil
	}
	if t := p.items[name[dot+1:]]; t != nil && t.kind == 'T' {
		return t
	}
	return nil
}

// what is the type of an item. It is read only when it is needed.
func (i *go_item) what() *go_form {
	if i.form == nil {
		if i.kind == 'T' && (i.text == "struct" || i.text == "interface") {
			i.form = &go_form{kind: f_other, text: i.text}
		} else {
			i.form = read_form(i.text)
		}
	}
	return i.form
}

// full is the name for people: http.Get, strings.Builder.WriteString.
func (i *go_item) full() string {
	if i.owner != nil {
		return i.owner.full() + "." + i.name
	}
	return i.home.short() + "." + i.name
}

// shown is how a program writes it: go.http.Get, but http.Client.Do for a method.
func (i *go_item) shown() string {
	if i.owner != nil {
		return i.full()
	}
	return "go." + i.full()
}

// short is what stands behind go. in Geer: http, or crypto.rand when rand alone isn't clear.
func (p *go_package) short() string {
	if paths := golib().short[p.name]; len(paths) == 1 && paths[0] == p.path {
		return p.name
	}
	return strings.ReplaceAll(p.path, "/", ".")
}

// ---- reading types ----

type form_reader struct {
	src     string
	pos     int
	letters map[string]*go_form
}

func read_form(text string) *go_form {
	r := &form_reader{src: text}
	return r.form()
}

func (r *form_reader) take(s string) bool {
	if strings.HasPrefix(r.src[r.pos:], s) {
		r.pos += len(s)
		return true
	}
	return false
}

func (r *form_reader) word() string {
	from := r.pos
	for r.pos < len(r.src) && !strings.ContainsRune(" ,()[]*", rune(r.src[r.pos])) {
		r.pos++
	}
	return r.src[from:r.pos]
}

func (r *form_reader) form() *go_form {
	from := r.pos
	f := &go_form{}
	switch {
	case r.take("*"):
		f.kind, f.elem = f_pointer, r.form()
	case r.take("[]"):
		f.kind, f.elem = f_slice, r.form()
	case r.take("["):
		f.kind = f_array
		f.size, _ = strconv.Atoi(r.word())
		r.take("]")
		f.elem = r.form()
	case r.take("map["):
		f.kind, f.key = f_map, r.form()
		r.take("]")
		f.elem = r.form()
	case r.take("chan "):
		f.elem = r.form()
	case r.take("func"):
		f.kind = f_func
		if r.take("[") {
			r.read_letters()
		}
		f.inputs, f.spread = r.inputs()
		f.results, _ = r.inputs()
	case r.take("$"):
		name := r.word()
		if shape := r.letters[name]; shape != nil {
			return shape
		}
		f.kind, f.name = f_letter, name
	default:
		f.name = r.word()
		switch {
		case f.name == "struct" || f.name == "interface" || f.name == "?" || strings.HasPrefix(f.name, "complex") || f.name == "Pointer":
			f.kind = f_other
		case strings.Contains(f.name, "."):
			f.kind = f_named
			if r.take("[") {
				for !r.take("]") {
					f.args = append(f.args, r.form())
					r.take(", ")
				}
			}
		default:
			f.kind = f_basic
		}
	}
	f.text = r.src[from:r.pos]
	return f
}

// read_letters reads [S=[]$E, E=o]. A letter that stands for a known shape is replaced by it.
func (r *form_reader) read_letters() {
	r.letters = map[string]*go_form{}
	for !r.take("]") {
		from := r.pos
		for r.src[r.pos] != '=' {
			r.pos++
		}
		name := r.src[from:r.pos]
		r.pos++
		if at := r.pos; strings.ContainsRune("oka?", rune(r.src[at])) && (r.src[at+1] == ',' || r.src[at+1] == ']') {
			r.letters[name] = &go_form{kind: f_letter, name: name, text: r.src[at : at+1]}
			if r.src[at] == '?' {
				r.letters[name].kind = f_other
			}
			r.pos++
		} else {
			r.letters[name] = r.form()
		}
		r.take(", ")
	}
	// S=[]$E is read before E, so the letters inside it still need their promise.
	var fill func(f *go_form)
	fill = func(f *go_form) {
		if f != nil && f.elem != nil && f.elem.kind == f_letter {
			if known := r.letters[f.elem.name]; known != nil {
				f.elem = known
			}
		}
	}
	for _, f := range r.letters {
		fill(f)
	}
}

func (r *form_reader) inputs() (out []go_input, spread bool) {
	r.take("(")
	for !r.take(")") {
		in := go_input{name: r.word()}
		r.take(" ")
		if r.take("...") {
			spread = true
		}
		in.form = r.form()
		out = append(out, in)
		r.take(", ")
	}
	return out, spread
}

// ---- questions about types ----

func (f *go_form) is(name string) bool { return f.kind == f_basic && f.name == name }

func (f *go_form) is_error() bool { return f.is("error") }

func (f *go_form) is_byte() bool { return f.is("byte") || f.is("uint8") }

// bytes_like is true for []byte and [32]byte.
func (f *go_form) bytes_like() bool {
	return (f.kind == f_slice || f.kind == f_array) && f.elem.is_byte()
}

// item is the type a name or a pointer to it stands for.
func (f *go_form) item() *go_item {
	if f.kind == f_pointer {
		f = f.elem
	}
	if f.kind != f_named || len(f.args) > 0 {
		return nil
	}
	return golib().find_type(f.name)
}

// under is what a named type is made of. Other types are their own.
func (f *go_form) under() *go_form {
	if f.kind != f_named {
		return f
	}
	if i := f.item(); i != nil {
		return i.what()
	}
	return &go_form{kind: f_other, text: f.text}
}

func (f *go_form) is_interface() bool { return f.under().text == "interface" }
func (f *go_form) is_struct() bool    { return f.under().text == "struct" }

// can_be_nil is true where Geer's none makes sense.
func (f *go_form) can_be_nil() bool {
	u := f.under()
	return u.kind == f_pointer || u.kind == f_slice || u.kind == f_map || u.kind == f_func || f.is_interface() || f.is("any") || f.is_error()
}

// flows_into says whether Go accepts a value of type f where it wants the type to.
func (f *go_form) flows_into(to *go_form) bool {
	if f.text == to.text {
		return true
	}
	if to.is_interface() {
		i := f.item()
		return i != nil && (i.by_value[to.name] || f.kind == f_pointer && i.by_pointer[to.name])
	}
	return f.kind == f_pointer && f.elem.text == to.text && to.is_struct()
}

// short_text is a type for people: *net/url.URL becomes url.URL.
func (f *go_form) short_text() string {
	switch f.kind {
	case f_pointer:
		return f.elem.short_text()
	case f_named:
		return f.name[strings.LastIndex(f.name, "/")+1:]
	}
	return f.text
}

// geer_type is what a Go value looks like in Geer, or nil when there is no way to show it.
// letters holds the types behind type parameters, one per call.
func geer_type(f *go_form, letters map[string]*typ) *typ {
	switch f.kind {
	case f_basic:
		switch f.name {
		case "bool":
			return bool_t
		case "string":
			return text_t
		case "int", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "byte", "rune":
			return int_t
		case "float32", "float64":
			return float_t
		case "uint", "uint64", "uintptr": // they may be bigger than Geer's whole numbers
			return go_value(f)
		case "any":
			return data_t
		case "error":
			return maybe_of(text_t)
		}
		return nil
	case f_named:
		if strings.HasPrefix(f.text, "iter.Seq[") {
			if t := geer_type(f.args[0], letters); t != nil {
				return list_of(t)
			}
			return nil
		}
		if f.item() == nil || f.under().kind == f_func && geer_callback(f.under(), letters) == nil {
			return nil
		}
		return go_value(f)
	case f_pointer:
		if f.item() == nil || f.item().text == "interface" {
			return nil
		}
		return go_value(f)
	case f_slice, f_array:
		if f.elem.is_byte() {
			return bytes_t
		}
		if t := geer_type(f.elem, letters); t != nil {
			return list_of(t)
		}
	case f_map:
		k, v := geer_type(f.key, letters), geer_type(f.elem, letters)
		if k != nil && v != nil && (k.kind == k_int || k.kind == k_text || k.kind == k_float) {
			return map_of(k, v)
		}
	case f_func:
		if !strings.Contains(f.text, "$") && geer_callback(f, letters) != nil {
			return go_value(f)
		}
	case f_letter:
		if letters == nil {
			return nil
		}
		if letters[f.name] == nil {
			letters[f.name] = new_var()
		}
		return letters[f.name]
	}
	return nil
}

func go_value(f *go_form) *typ { return &typ{kind: k_go, native: f} }

// geer_callback is the Geer side of a function that Go calls: its inputs and its result.
// An error among the results is not Geer's business: fail() turns into it.
func geer_callback(f *go_form, letters map[string]*typ) *typ {
	if f.spread {
		return nil
	}
	t := &typ{kind: k_callback}
	for _, in := range f.inputs {
		g := geer_type(in.form, letters)
		if g == nil {
			return nil
		}
		t.args = append(t.args, g)
	}
	results := f.results
	if n := len(results); n > 0 && results[n-1].form.is_error() {
		results = results[:n-1]
	}
	switch len(results) {
	case 0:
		t.args = append(t.args, none_t)
	case 1:
		g := geer_type(results[0].form, letters)
		if g == nil {
			return nil
		}
		t.args = append(t.args, g)
	default:
		return nil
	}
	return t
}

// go_plain is the Geer type a Go value turns into where Geer needs one of its own:
// a time.Duration is a whole number, url.Values a map. nil when there is none.
func go_plain(t *typ) *typ {
	t = real(t)
	if t.kind != k_go {
		return nil
	}
	f := t.native
	if f.is("uint") || f.is("uint64") || f.is("uintptr") {
		return int_t
	}
	if f.kind != f_named {
		return nil
	}
	u := f.under()
	switch u.kind {
	case f_basic, f_slice, f_array, f_map:
		p := geer_type(u, nil)
		if p != nil && p.kind == k_go { // type Hash uint
			return int_t
		}
		return p
	}
	return nil
}
