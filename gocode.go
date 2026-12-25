package main

import (
	"fmt"
	"strings"
)

// This file writes the Go code for go.package.Name. The calls are plain Go calls, checked
// and compiled like any other. Values that look the same on both sides go through untouched.

func (w *writer) go_import(path string) string {
	name := "go_" + strings.NewReplacer("/", "_", ".", "_", "-", "_").Replace(path)
	w.go_imports[path] = name
	return name
}

// go_text writes a Go type.
func (w *writer) go_text(f *go_form, letters map[string]*typ) string {
	switch f.kind {
	case f_named:
		dot := strings.LastIndex(f.name, ".")
		text := w.go_import(f.name[:dot]) + f.name[dot:]
		if len(f.args) > 0 {
			parts := []string{}
			for _, a := range f.args {
				parts = append(parts, w.go_text(a, letters))
			}
			text += "[" + strings.Join(parts, ", ") + "]"
		}
		return text
	case f_pointer:
		return "*" + w.go_text(f.elem, letters)
	case f_slice:
		return "[]" + w.go_text(f.elem, letters)
	case f_array:
		return fmt.Sprintf("[%d]%s", f.size, w.go_text(f.elem, letters))
	case f_map:
		return "map[" + w.go_text(f.key, letters) + "]" + w.go_text(f.elem, letters)
	case f_func:
		in, out := []string{}, []string{}
		for _, i := range f.inputs {
			in = append(in, w.go_text(i.form, letters))
		}
		for _, r := range f.results {
			out = append(out, w.go_text(r.form, letters))
		}
		return "func(" + strings.Join(in, ", ") + ") (" + strings.Join(out, ", ") + ")"
	case f_letter:
		return w.go_type(letters[f.name])
	}
	return f.name
}

// same_text is true when a Go type and its Geer form are the same thing for the Go compiler.
func (w *writer) same_text(f *go_form, letters map[string]*typ) bool {
	return w.go_text(f, letters) == w.go_type(geer_type(f, letters))
}

// change writes a function that turns one item of a list or map into its other form.
func (w *writer) change(from, to string, code string) string {
	return "func(v " + from + ") " + to + " { return " + code + " }"
}

// from_go turns the code of a Go value into code for the Geer value.
func (w *writer) from_go(code string, f *go_form, letters map[string]*typ) string {
	switch f.kind {
	case f_basic:
		switch f.name {
		case "int", "int8", "int16", "int32", "uint8", "uint16", "uint32", "byte", "rune":
			return "int64(" + code + ")"
		case "float32":
			return "float64(" + code + ")"
		case "any":
			return "rt.FromAny(" + code + ")"
		case "error":
			return "rt.ErrorText(" + code + ")"
		}
	case f_named:
		if len(f.args) > 0 { // iter.Seq
			item := f.args[0]
			return "rt.FromSeq(" + code + ", " + w.change(w.go_text(item, letters), w.go_type(geer_type(item, letters)), w.from_go("v", item, letters)) + ")"
		}
	case f_slice, f_array:
		if f.kind == f_array {
			code = "func() []" + w.go_text(f.elem, letters) + " { v := " + code + "; return v[:] }()"
		}
		if f.elem.is_byte() {
			return "rt.Bytes(" + code + ")"
		}
		if f.elem.is("int") {
			return "rt.FromInts(" + code + ")"
		}
		item := w.go_type(geer_type(f.elem, letters))
		if w.same_text(f.elem, letters) {
			return "rt.Wrap[" + item + "](" + code + ")"
		}
		return "rt.FromSlice(" + code + ", " + w.change(w.go_text(f.elem, letters), item, w.from_go("v", f.elem, letters)) + ")"
	case f_map:
		k, v := w.go_type(geer_type(f.key, letters)), w.go_type(geer_type(f.elem, letters))
		return "rt.FromMap(" + code + ", " + w.change(w.go_text(f.key, letters), k, w.from_go("v", f.key, letters)) + ", " + w.change(w.go_text(f.elem, letters), v, w.from_go("v", f.elem, letters)) + ")"
	}
	return code
}

// go_plain_code turns a Go value into the Geer value it stands for: a time.Duration into
// its number.
func (w *writer) go_plain_code(code string, t *typ) string {
	f := real(t).native
	u := f.under()
	if u.is("uint") || u.is("uint64") || u.is("uintptr") {
		return "rt.Whole(" + code + ")"
	}
	if u.kind == f_array {
		return w.from_go(code, u, nil)
	}
	return w.from_go(w.go_text(u, nil)+"("+code+")", u, nil)
}

// to_go turns the code of a Geer value of type have into code for a Go value.
func (w *writer) to_go(code string, have *typ, f *go_form, letters map[string]*typ) string {
	have = real(have)
	if have.kind == k_go {
		if have.native.text == f.text || f.is_interface() || f.is("any") {
			return code
		}
		if have.native.kind == f_pointer && have.native.elem.text == f.text {
			return "(*" + code + ")"
		}
		return w.to_go(w.go_plain_code(code, have), go_plain(have), f, letters)
	}
	switch f.kind {
	case f_named:
		if len(f.args) > 0 { // iter.Seq
			return "rt.ToSeq(" + code + ", " + w.change(w.go_type(have.args[0]), w.go_text(f.args[0], letters), w.to_go("v", have.args[0], f.args[0], letters)) + ")"
		}
		return w.go_text(f, letters) + "(" + w.to_go(code, have, f.under(), letters) + ")"
	case f_basic:
		switch f.name {
		case "int":
			return "rt.Int(" + code + ")"
		case "int8", "int16", "int32", "uint8", "uint16", "uint32", "uint", "uint64", "uintptr", "byte", "rune":
			return "rt.Fit[" + f.name + "](" + code + ")"
		case "float32":
			return "float32(" + code + ")"
		case "float64":
			if have.kind == k_int {
				return "float64(" + code + ")"
			}
		case "any":
			return "rt.ToAny(" + code + ")"
		case "error":
			return "rt.MakeError(" + code + ")"
		}
	case f_slice:
		if f.elem.is_byte() {
			return "[]byte(" + code + ")"
		}
		if f.elem.is("int") {
			return "rt.ToInts(" + code + ")"
		}
		if w.same_text(f.elem, letters) {
			return code + ".V"
		}
		item := real(have.args[0])
		return "rt.ToSlice(" + code + ", " + w.change(w.go_type(item), w.go_text(f.elem, letters), w.to_go("v", item, f.elem, letters)) + ")"
	case f_array:
		slice := &go_form{kind: f_slice, elem: f.elem, text: "[]" + f.elem.text}
		return fmt.Sprintf("%s(rt.Exactly(%s, %d))", w.go_text(f, letters), w.to_go(code, have, slice, letters), f.size)
	case f_map:
		k, v := real(have.args[0]), real(have.args[1])
		return "rt.ToMap(" + code + ", " + w.change(w.go_type(k), w.go_text(f.key, letters), w.to_go("v", k, f.key, letters)) + ", " + w.change(w.go_type(v), w.go_text(f.elem, letters), w.to_go("v", v, f.elem, letters)) + ")"
	}
	return code
}

// waits is true for calls that may take long, or call the program back from elsewhere.
func (u *go_use) waits() bool {
	if u.item == nil {
		return true
	}
	if strings.Contains(u.item.home.flags, "w") || u.item.flags != "" && strings.Contains(u.item.flags, "f") {
		return true
	}
	for _, in := range u.form.inputs {
		if strings.HasPrefix(in.form.text, "io.") {
			return true
		}
	}
	return false
}

func (u *go_use) shows_first() bool {
	return u.item != nil && (strings.Contains(u.item.flags, "f") || strings.Contains(u.item.home.flags, "f") && (u.failing || u.shape == "none"))
}

func (u *go_use) calls_back() bool {
	return u.item != nil && (strings.Contains(u.item.flags, "b") || strings.Contains(u.item.home.flags, "b"))
}

// go_code writes one use of Go's library.
func (w *writer) go_code(u *go_use) string {
	i := u.item
	switch {
	case u.makes:
		return w.go_new(u)
	case i != nil && u.shape == "" && u.recv != nil: // a field
		return w.from_go(w.x(u.recv)+"."+i.name, i.what(), nil)
	case i != nil && u.shape == "":
		code := w.go_import(i.home.path) + "." + i.name
		if i.kind == 'C' && i.what().kind == f_basic { // most constants have no type of their own
			code = i.what().name + "(" + code + ")"
		}
		return w.from_go(code, i.what(), nil)
	}
	return w.go_call(u)
}

func (w *writer) go_new(u *go_use) string {
	under := u.item.what()
	if under.text == "struct" {
		parts := []string{}
		for n, a := range u.args {
			parts = append(parts, u.names[n]+": "+w.go_arg(u, a))
		}
		fields := "{" + strings.Join(parts, ", ") + "}"
		if u.form.kind == f_pointer {
			return "(&" + w.go_text(u.form.elem, nil) + fields + ")"
		}
		return "(" + w.go_text(u.form, nil) + fields + ")"
	}
	name := w.go_text(u.form, nil)
	if len(u.args) > 0 {
		return name + "(" + w.go_arg(u, u.args[0]) + ")"
	}
	switch under.kind {
	case f_map:
		return "make(" + name + ")"
	case f_slice, f_array:
		return "(" + name + "{})"
	}
	zero := map[string]string{"bool": "false", "string": `""`}[under.name]
	if zero == "" {
		zero = "0"
	}
	return name + "(" + zero + ")"
}

// only_look are packages whose functions read the bytes they get and keep nothing of them.
var only_look = map[string]bool{"bytes": true, "crypto/md5": true, "crypto/sha1": true, "crypto/sha256": true, "crypto/sha512": true,
	"encoding/hex": true, "hash/adler32": true, "hash/crc32": true, "hash/crc64": true, "unicode/utf8": true}

// borrows is true when a call may look at Geer's own bytes. Everywhere else it gets a copy,
// because Go is free to write into bytes and Geer's never change.
func (u *go_use) borrows() bool {
	i := u.item
	if i == nil || i.writes != "" {
		return false
	}
	if i.kind == 'M' { // every Write promises not to change or keep its input, see io.Writer
		return (i.name == "Write" || i.name == "WriteAt") && len(u.form.inputs) > 0 && u.form.inputs[0].form.text == "[]byte"
	}
	if i.kind != 'F' || !only_look[i.home.path] {
		return false
	}
	for _, in := range u.form.inputs {
		if in.name == "dst" {
			return false
		}
	}
	for _, r := range u.form.results {
		if r.form.kind == f_pointer || r.form.is_interface() {
			return false
		}
	}
	return true
}

func (w *writer) go_arg(u *go_use, a *go_arg) string {
	switch a.how {
	case "nil":
		return "nil"
	case "any":
		code := w.x(a.x)
		switch t := real(w.now(a.x)); t.kind {
		case k_go, k_int, k_float, k_bool, k_text:
			return code
		}
		return "rt.ToAny(" + code + ")"
	case "count":
		return w.x(a.x)
	case "text":
		if u.borrows() {
			return "rt.Borrow(" + w.x(a.x) + ")"
		}
		return "[]byte(" + w.x(a.x) + ")"
	case "rune":
		return "rt.Rune(" + w.x(a.x) + ")"
	case "byte":
		return "rt.Fit[byte](int64(rt.Rune(" + w.x(a.x) + ")))"
	case "error":
		return "rt.MakeError(" + w.x(a.x) + ")"
	case "reader":
		return w.go_import("strings") + ".NewReader(string(" + w.x(a.x) + "))"
	case "func":
		return w.go_back(u, a)
	case "direct":
		return w.go_import(a.item.home.path) + "." + a.item.name
	}
	if a.form.text == "[]byte" && real(a.want).kind == k_bytes && u.borrows() {
		return "rt.Borrow(" + w.x(a.x) + ")"
	}
	return w.to_go(w.x(a.x), a.want, a.form, u.letters)
}

// go_back writes a function of the program so that Go can call it.
func (w *writer) go_back(u *go_use, a *go_arg) string {
	f := a.form.under()
	inputs, given := []string{}, []string{}
	for n, in := range f.inputs {
		name := fmt.Sprintf("p%d", n)
		inputs = append(inputs, name+" "+w.go_text(in.form, u.letters))
		given = append(given, w.from_go(name, in.form, u.letters))
	}
	list := "(" + strings.Join(given, ", ") + ")"
	result := real(a.call.args[len(a.call.args)-1])
	call := ""
	if l, ok := a.x.(*lambda_lit); ok {
		call = "(" + w.lambda(l, "go") + ")" + list
	} else {
		call = a.back.go_name + list
		if result.kind != k_none {
			call = w.convert(call, a.back.result, result, "")
		}
	}
	results, failing := f.results, false
	if n := len(results); n > 0 && results[n-1].form.is_error() {
		results, failing = results[:n-1], true
	}
	names := []string{}
	body := call
	if len(results) > 0 {
		names = append(names, "r "+w.go_text(results[0].form, u.letters))
		body = "r = " + w.to_go(call, result, results[0].form, u.letters)
	} else if a.back != nil && !is_kind(a.back.result, k_none) {
		body = "_ = " + call
	}
	if failing {
		names = append(names, "e error")
	}
	head := "func(" + strings.Join(inputs, ", ") + ") "
	if len(names) > 0 {
		head += "(" + strings.Join(names, ", ") + ") "
	}
	inside := "func() { " + body + " }"
	waits := u.waits()
	code := ""
	switch {
	case failing && waits:
		code = head + "{ e = rt.BackError(" + inside + "); return }"
	case failing:
		code = head + "{ e = rt.Guard(" + inside + "); return }"
	case waits && len(f.inputs) > 0 && f.inputs[0].form.text == "net/http.ResponseWriter":
		code = head + "{ if !rt.Served(" + inside + ") { " + w.go_import("net/http") + `.Error(p0, "Something went wrong", 500) } }`
	case waits && len(results) > 0:
		code = head + "{ rt.Back(" + inside + ", true); return }"
	case waits:
		code = head + "{ rt.Back(" + inside + ", false) }"
	case len(results) > 0:
		code = head + "{ " + body + "; return }"
	default:
		code = head + "{ " + body + " }"
	}
	if u.calls_back() {
		return "rt.Begun(" + code + ")"
	}
	return code
}

// go_call writes a call. The short form is a plain Go call. The long one is for calls that
// wait, give several values, or fill bytes.
func (w *writer) go_call(u *go_use) string {
	i := u.item
	target := ""
	long := u.waits() || u.fill >= 0 || u.fresh || u.copies || u.shape == "maybe" || u.shape == "record"
	switch {
	case u.recv == nil:
		target = w.go_import(i.home.path) + "." + i.name
	case i == nil:
		target = w.x(u.recv)
	default:
		target = w.x(u.recv) + "." + i.name
	}
	args := []string{}
	for _, a := range u.args {
		args = append(args, w.go_arg(u, a))
	}
	if !long {
		if u.spread {
			args[len(args)-1] += "..."
		}
		code := target + "(" + strings.Join(args, ", ") + ")"
		if u.shape == "none" {
			if u.failing {
				return "rt.Check(" + code + ")"
			}
			return code
		}
		if u.failing {
			code = w.go_try(u.results[0].form) + "(" + code + ")"
		}
		return w.from_go(code, u.results[0].form, u.letters)
	}

	var b strings.Builder
	quick := !u.waits() && u.fill < 0 && !u.fresh // nothing in between, so nothing has to be kept
	if u.shape == "none" {
		b.WriteString("func() { ")
	} else {
		b.WriteString("func() " + w.go_type(u.result()) + " { ")
	}
	if u.recv != nil && i != nil && !quick {
		if keeps_place(u.recv) && strings.Contains(i.flags, "p") && w.go_value(u.recv) {
			target = w.x(u.recv) + "." + i.name // the method works on the value where it lies
		} else {
			b.WriteString("self := " + w.x(u.recv) + "; ")
			target = "self." + i.name
		}
	}
	for n, code := range args { // worked out first, because they may need the program's turn
		if code == "nil" {
			continue
		}
		if f := u.args[n].form; u.copies && f.kind == f_slice && f.elem.kind == f_letter {
			code = "rt.CopyOf(" + code + ")"
			args[n] = code
		}
		if quick {
			continue
		}
		fmt.Fprintf(&b, "a%d := %s; ", n, code)
		args[n] = fmt.Sprintf("a%d", n)
	}
	if u.fill >= 0 {
		fmt.Fprintf(&b, "buf := make([]byte, rt.Size(%s)); ", args[u.fill])
		args[u.fill] = "buf"
	}
	if u.fresh {
		b.WriteString("buf := make([]byte, len(a0)); ")
		args = append([]string{"buf"}, args...)
	}
	if u.spread {
		args[len(args)-1] += "..."
	}
	names := []string{}
	for n, r := range u.results {
		if !quick {
			fmt.Fprintf(&b, "var r%d %s; ", n, w.go_text(r.form, u.letters))
		}
		names = append(names, fmt.Sprintf("r%d", n))
	}
	if u.failing {
		if !quick {
			b.WriteString("var e error; ")
		}
		names = append(names, "e")
	}
	call := target + "(" + strings.Join(args, ", ") + ")"
	if len(names) > 0 && quick {
		call = strings.Join(names, ", ") + " := " + call
	} else if len(names) > 0 {
		call = strings.Join(names, ", ") + " = " + call
	}
	if u.shows_first() {
		b.WriteString("rt.Flush(); ")
	}
	if u.waits() {
		call = "rt.Wait(func() { " + call + " })"
	}
	b.WriteString(call + "; ")
	switch {
	case u.failing && u.fill >= 0:
		b.WriteString("rt.CheckPart(r0, e); ")
	case u.failing && u.shape == "one" && w.go_try(u.results[0].form) == "rt.TryPart":
		b.WriteString("rt.CheckPart(len(r0), e); ")
	case u.failing:
		b.WriteString("rt.Check(e); ")
	}
	value := func(n int) string {
		if n == 0 && u.fill >= 0 {
			return "rt.Bytes(buf[:r0])"
		}
		return w.from_go(fmt.Sprintf("r%d", n), u.results[n].form, u.letters)
	}
	switch u.shape {
	case "one":
		switch {
		case u.fresh && len(u.results) > 0: // XORBytes says how many it wrote
			b.WriteString("return rt.Bytes(buf[:r0])")
		case u.fresh:
			b.WriteString("return rt.Bytes(buf)")
		default:
			b.WriteString("return " + value(0))
		}
	case "maybe":
		t := real(u.result())
		if inner := geer_type(u.results[0].form, u.letters); inner.kind == k_maybe {
			b.WriteString("_ = r1; return " + value(0))
			break
		}
		name := w.go_type(t)
		fmt.Fprintf(&b, "if !r1 { return %s{} }; return %s{V: %s, Has: true}", name, name, value(0))
	case "record":
		parts := []string{}
		t := u.result()
		for n, f := range t.fields {
			parts = append(parts, "F_"+f+": "+value(n))
		}
		b.WriteString("return &" + w.record(t) + "{" + strings.Join(parts, ", ") + "}")
	}
	b.WriteString(" }()")
	return b.String()
}

// go_value is true when the code of x is a Go struct itself and not a pointer to one.
func (w *writer) go_value(x expr) bool {
	t := strip(w.v.types[x])
	return t.kind == k_go && t.native.kind == f_named
}

// go_try picks how an error is checked. Text that came together with the end of the input,
// like a last line without a line break, still counts.
func (w *writer) go_try(f *go_form) string {
	if f.is("string") || f.kind == f_slice && f.elem.is_byte() {
		return "rt.TryPart"
	}
	return "rt.Try"
}
