package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type type_kind int

const (
	k_var type_kind = iota
	k_int
	k_float
	k_bool
	k_text
	k_bytes
	k_data
	k_socket
	k_server
	k_udp
	k_request
	k_reply
	k_answer
	k_task // work in the background; args[0] is its result
	k_none
	k_list
	k_map
	k_record
	k_maybe // either none or a value of args[0]
	k_fn
	k_go       // a value of a Go type, see golib.go
	k_callback // a function parameter of a built-in: args are its inputs, last one its result
)

// typ is what Geer knows about a value. A k_var is "not known yet" and gets linked later.
type typ struct {
	kind   type_kind
	args   []*typ
	fields []string
	fn     *fn_decl
	lambda *lambda_lit
	link   *typ
	native *go_form      // the type of a k_go
	born   []*record_lit // where a record type was written down
}

var (
	int_t    = &typ{kind: k_int}
	float_t  = &typ{kind: k_float}
	bool_t   = &typ{kind: k_bool}
	text_t   = &typ{kind: k_text}
	bytes_t  = &typ{kind: k_bytes}
	data_t   = &typ{kind: k_data}
	socket_t = &typ{kind: k_socket}
	server_t = &typ{kind: k_server}
	udp_t    = &typ{kind: k_udp}
	none_t   = &typ{kind: k_none}
)

func new_var() *typ                    { return &typ{} }
func list_of(t *typ) *typ              { return &typ{kind: k_list, args: []*typ{t}} }
func map_of(k, v *typ) *typ            { return &typ{kind: k_map, args: []*typ{k, v}} }
func is_kind(t *typ, k type_kind) bool { return real(t).kind == k }
func is_number(t *typ) bool            { k := real(t).kind; return k == k_int || k == k_float }

// real follows links to the type that was found in the end.
func real(t *typ) *typ {
	for t.link != nil {
		t = t.link
	}
	return t
}

func maybe_of(t *typ) *typ { return &typ{kind: k_maybe, args: []*typ{t}} }

// strip gives the type a value has when it is not none.
func strip(t *typ) *typ {
	t = real(t)
	for t.kind == k_maybe {
		t = real(t.args[0])
	}
	return t
}

// contains looks for v inside t. Records are pointers, so a record may hold its own type
// and the search stops there. That is what makes trees and linked lists possible.
func contains(t, v *typ) bool {
	t = real(t)
	if t == v {
		return true
	}
	if t.kind == k_record || t.kind == k_var {
		return false
	}
	for _, a := range t.args {
		if contains(a, v) {
			return true
		}
	}
	return false
}

func resolved(t *typ) bool { return resolved_in(t, map[*typ]bool{}) }

func resolved_in(t *typ, seen map[*typ]bool) bool {
	t = real(t)
	if t.kind == k_var {
		return false
	}
	if seen[t] {
		return true
	}
	seen[t] = true
	for _, a := range t.args {
		if !resolved_in(a, seen) {
			return false
		}
	}
	return true
}

// trail lists how to take back the changes of a unify that is only a try.
var trail *[]func()

func join_types(from, to *typ) {
	if trail != nil {
		*trail = append(*trail, func() { from.link = nil })
	}
	from.link = to
}

// attempt runs f and undoes every change to types when it says no.
func attempt(f func() bool) bool {
	old, steps := trail, []func(){}
	trail = &steps
	ok := f()
	trail = old
	if !ok {
		for i := len(steps) - 1; i >= 0; i-- {
			steps[i]()
		}
	} else if old != nil {
		*old = append(*old, steps...)
	}
	return ok
}

// stretch_field may start the inference over when two records differ only because one
// field is none or decimal in one of them.
var stretch_field func(record *typ, name string, x, y *typ)

// unify makes two types the same, or says that they can't be.
// An unknown type may already have fields, when x.name was read before x was known.
func unify(a, b *typ) bool {
	a, b = real(a), real(b)
	if a == b {
		return true
	}
	if a.kind == k_var && b.kind == k_var {
		join_types(a, b)
		for i, name := range a.fields {
			if j := b.field(name); j < 0 {
				if trail != nil {
					fields, args := b.fields, b.args
					*trail = append(*trail, func() { b.fields, b.args = fields, args })
				}
				b.fields = append(b.fields, name)
				b.args = append(b.args, a.args[i])
			} else if !unify(a.args[i], b.args[j]) {
				return false
			}
		}
		return true
	}
	if b.kind == k_var {
		a, b = b, a
	}
	if a.kind == k_var {
		if contains(b, a) || len(a.fields) > 0 && b.kind != k_record {
			return false
		}
		join_types(a, b)
		for i, name := range a.fields {
			if j := b.field(name); j < 0 || !unify(a.args[i], b.args[j]) {
				return false
			}
		}
		return true
	}
	if a.kind == k_go && b.kind == k_go {
		return a.native.text == b.native.text
	}
	if a.kind != b.kind || a.fn != b.fn || a.lambda != b.lambda || len(a.args) != len(b.args) {
		return false
	}
	if a.kind == k_record {
		for _, name := range a.fields {
			if b.field(name) < 0 {
				return false
			}
		}
		if trail != nil {
			born := a.born
			*trail = append(*trail, func() { a.born = born })
		}
		a.born = append(a.born[:len(a.born):len(a.born)], b.born...)
		join_types(b, a) // from here on they are one type, which also ends loops
		for i, name := range b.fields {
			x, y := a.args[a.field(name)], b.args[i]
			if trail == nil && stretch_field != nil {
				stretch_field(a, name, x, y)
			}
			if !unify(x, y) {
				return false
			}
		}
		return true
	}
	for i := range a.args {
		if !unify(a.args[i], b.args[i]) {
			return false
		}
	}
	return true
}

// settle gives a plain type to everything that never became known.
func settle(t *typ, seen map[*typ]bool) {
	t = real(t)
	if t.kind == k_var {
		if len(t.fields) == 0 {
			t.link = text_t
			return
		}
		t.kind = k_record
	}
	if seen[t] {
		return
	}
	seen[t] = true
	for _, a := range t.args {
		settle(a, seen)
	}
}

func (t *typ) field(name string) int {
	for i, f := range t.fields {
		if f == name {
			return i
		}
	}
	return -1
}

// type_key is a text that is equal for equal types.
func type_key(t *typ) string { return type_key_in(t, nil) }

// above holds the records around t. A record inside itself is written as a step back.
func type_key_in(t *typ, above []*typ) string {
	t = real(t)
	switch t.kind {
	case k_var:
		return "?"
	case k_record:
		for i, r := range above {
			if r == t {
				return "^" + strconv.Itoa(len(above)-i)
			}
		}
		above = append(above[:len(above):len(above)], t)
		parts := make([]string, len(t.fields))
		for i, f := range t.fields {
			parts[i] = f + ":" + type_key_in(t.args[i], above)
		}
		sort.Strings(parts)
		return "{" + strings.Join(parts, ",") + "}"
	case k_go:
		return "go " + t.native.text
	case k_fn:
		if t.lambda != nil {
			return fmt.Sprintf("fn %p", t.lambda)
		}
		return "fn " + t.fn.unit.name + "." + t.fn.name
	}
	parts := []string{}
	for _, a := range t.args {
		parts = append(parts, type_key_in(a, above))
	}
	return string(rune('a'+int(t.kind))) + "<" + strings.Join(parts, ",") + ">"
}

func types_key(ts []*typ) string {
	parts := make([]string, len(ts))
	for i, t := range ts {
		parts[i] = type_key(t)
	}
	return strings.Join(parts, ";")
}

// describe names a type for people.
func describe(t *typ, lang string) string {
	t = real(t)
	tr := lang == "tr"
	pick := func(e, r string) string {
		if tr {
			return r
		}
		return e
	}
	switch t.kind {
	case k_int:
		return pick("a whole number", "tam sayı")
	case k_float:
		return pick("a decimal number", "ondalıklı sayı")
	case k_bool:
		return "true/false"
	case k_text:
		return pick("text", "metin")
	case k_bytes:
		return pick("bytes", "bayt verisi")
	case k_data:
		return pick("JSON data", "JSON verisi")
	case k_socket:
		return pick("a connection", "bağlantı")
	case k_server:
		return pick("a server", "sunucu")
	case k_udp:
		return pick("a UDP socket", "UDP soketi")
	case k_task:
		return pick("a task", "arka plan işi")
	case k_request:
		return pick("a request", "istek")
	case k_reply:
		return pick("a reply", "cevap")
	case k_answer:
		return pick("a web answer", "web cevabı")
	case k_none:
		return pick("nothing", "hiçbir şey")
	case k_list:
		in := real(t.args[0])
		many := map[type_kind][2]string{k_int: {"whole numbers", "tam sayı"}, k_float: {"decimal numbers", "ondalıklı sayı"}, k_text: {"texts", "metin"},
			k_list: {"lists", "liste"}, k_map: {"maps", "sözlük"}, k_record: {"records", "kayıt"}, k_bool: {"true/false values", "true/false"}}
		if n, ok := many[in.kind]; ok {
			return pick("a list of "+n[0], n[1]+" listesi")
		}
		return pick("a list", "liste")
	case k_map:
		return pick("a map", "sözlük")
	case k_record:
		return pick("a record", "kayıt") + " {" + strings.Join(t.fields, ", ") + "}"
	case k_maybe:
		if is_kind(t.args[0], k_var) {
			return "none"
		}
		return describe(t.args[0], lang) + pick(" or none", " ya da none")
	case k_go:
		if t.native.under().kind == f_func {
			return pick("a function", "fonksiyon")
		}
		return pick("a Go value ("+t.native.short_text()+")", "Go değeri ("+t.native.short_text()+")")
	case k_fn, k_callback:
		return pick("a function", "fonksiyon")
	}
	if len(t.fields) > 0 {
		return pick("a record", "kayıt") + " {" + strings.Join(t.fields, ", ") + "}"
	}
	return pick("something unknown", "bilinmeyen bir şey")
}
