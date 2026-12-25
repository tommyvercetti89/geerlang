//go:build go1.24

// Bridge writes golib.gz, the list of everything Geer programs can use from Go's standard
// library with go.package.Name. Run it in Geer's own folder after every change of Go:
//
//	go run ./bridge
//
// It reads the source of the Go that runs it. Only what exists on Windows, Linux and macOS
// gets in, so a program that works on one of them also compiles for the others.
package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/doc"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// systems have to agree about a name before it gets into the list. The first one also gives
// the texts and shows which functions write into the bytes they get.
var systems = []string{"linux", "windows", "darwin"}

// left_out are packages that make no sense in Geer: they need pointers, tags, drivers from
// outside, or repeat what the language already does.
var left_out = []string{"unsafe", "syscall", "reflect", "plugin", "embed", "os/signal", "errors", "iter", "maps", "structs", "unique", "weak", "arena", "C",
	"testing", "testing/*", "net/rpc", "net/rpc/*", "net/http/pprof", "net/http/cgi", "net/http/fcgi", "log/syslog", "time/tzdata", "go/importer", "crypto/mlkem/mlkemtest",
	"database/*", "runtime/*", "internal/*", "vendor/*", "cmd/*", "simd", "simd/*"}

// refused are functions that would quietly do nothing in Geer, with the reason Geer gives.
var refused = map[string]string{
	"sort.Slice": "sort", "sort.SliceStable": "sort", "runtime.Goexit": "exit", "runtime.SetFinalizer": "pointer", "runtime.KeepAlive": "pointer",
	"runtime.BlockProfile": "pointer", "runtime.GoroutineProfile": "pointer", "runtime.MemProfile": "pointer", "runtime.MutexProfile": "pointer",
	"runtime.ThreadCreateProfile": "pointer", "runtime.Callers": "pointer",
	"encoding/binary.Read": "pointer", "encoding/binary.Decode": "pointer", "encoding/binary.Encode": "bytes",
}

// fills_pointer finds functions that put their answer into a pointer given as any.
var fills_pointer = regexp.MustCompile(`^(Unmarshal|Decode|S?F?[Ss]can|ConvertValue)`)

// waiting are packages whose calls can take long, so other tasks go on meanwhile.
// Those with an f also show everything printed so far before they start. Those with a b
// may call a function of the program from another place while it does something else.
var waiting = map[string]string{
	"archive/tar": "w", "archive/zip": "w", "bufio": "w", "compress/bzip2": "w", "compress/flate": "w", "compress/gzip": "w", "compress/lzw": "w", "compress/zlib": "w",
	"context": "wb", "crypto/tls": "wfb", "io": "w", "io/fs": "w", "io/ioutil": "w", "log": "wf", "log/slog": "wf", "mime/multipart": "w",
	"mime/quotedprintable": "w", "net": "wfb", "net/http": "wfb", "net/http/cookiejar": "wb", "net/http/httptest": "wfb",
	"net/http/httptrace": "wb", "net/http/httputil": "wfb", "net/smtp": "wfb", "net/textproto": "wf",
	"os": "w", "os/exec": "wfb", "os/user": "w", "path/filepath": "w", "sync": "wfb", "crypto/rand": "w", "expvar": "wb",
	"encoding/csv": "w", "encoding/gob": "w", "encoding/json": "w", "encoding/xml": "w", "text/tabwriter": "w",
}

type world struct {
	system string
	fset   *token.FileSet
	known  map[string]*pack
	infos  *types.Info
	ctx    build.Context
}

type pack struct {
	types *types.Package
	files []*ast.File
}

func (w *world) Import(path string) (*types.Package, error) { return w.ImportFrom(path, "", 0) }

func (w *world) ImportFrom(path, dir string, _ types.ImportMode) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	b, err := w.ctx.Import(path, dir, 0)
	if err != nil {
		return nil, err
	}
	if p := w.known[b.ImportPath]; p != nil {
		return p.types, nil
	}
	p := &pack{}
	for _, name := range b.GoFiles {
		f, err := parser.ParseFile(w.fset, filepath.Join(b.Dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		p.files = append(p.files, f)
	}
	conf := types.Config{Importer: w, Sizes: types.SizesFor("gc", "amd64"), IgnoreFuncBodies: w.system != systems[0], Error: func(error) {}}
	p.types, _ = conf.Check(b.ImportPath, w.fset, p.files, w.infos)
	w.known[b.ImportPath] = p
	return p.types, nil
}

func new_world(system string) *world {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = system, "amd64", false
	w := &world{system: system, fset: token.NewFileSet(), known: map[string]*pack{}, ctx: ctx}
	w.infos = &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Types: map[ast.Expr]types.TypeAndValue{}}
	return w
}

func main() {
	if err := write_list(); err != nil {
		fmt.Fprintln(os.Stderr, "bridge:", err)
		os.Exit(1)
	}
}

func write_list() error {
	if _, err := os.Stat("rt"); err != nil {
		return fmt.Errorf("run this in Geer's own folder")
	}
	said, err := exec.Command("go", "list", "std").Output()
	if err != nil {
		return err
	}
	var paths []string
	for _, p := range strings.Fields(string(said)) {
		if !is_left_out(p) {
			paths = append(paths, p)
		}
	}
	since, err := read_history(filepath.Join(runtime.GOROOT(), "api"))
	if err != nil {
		return err
	}
	var worlds []*world
	for _, system := range systems {
		w := new_world(system)
		for _, p := range paths {
			if _, err := w.Import(p); err != nil {
				return fmt.Errorf("%s on %s: %v", p, system, err)
			}
		}
		worlds = append(worlds, w)
	}
	first := worlds[0]
	first.follow_writes()
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", strings.TrimPrefix(runtime.Version(), "go"))
	all_interfaces := first.interfaces(paths)
	for _, path := range paths {
		lines := []map[string]bool{}
		for _, w := range worlds[1:] {
			seen, owner := map[string]bool{}, ""
			w.describe(path, nil, since, func(_, line string) {
				owner = owner_of(owner, line)
				seen[owner+"\n"+line] = true
			})
			lines = append(lines, seen)
		}
		owner, missing := "", "" // the members of a type that isn't everywhere stay out too
		first.describe(path, all_interfaces, since, func(extra, line string) {
			owner = owner_of(owner, line)
			for _, other := range lines {
				if !other[owner+"\n"+line] {
					if line[0] == 'T' {
						missing = owner
					}
					return
				}
			}
			if owner == "" || owner != missing {
				b.WriteString(line + "\t" + extra + "\n")
			}
		})
	}
	var out bytes.Buffer
	z, _ := gzip.NewWriterLevel(&out, gzip.BestCompression)
	z.Write([]byte(b.String()))
	if err := z.Close(); err != nil {
		return err
	}
	if len(os.Args) > 1 && os.Args[1] == "--text" {
		fmt.Print(b.String())
		return nil
	}
	fmt.Printf("golib.gz: %d packages, %d lines, %d KB\n", len(paths), strings.Count(b.String(), "\n"), out.Len()>>10)
	return os.WriteFile("golib.gz", out.Bytes(), 0o644)
}

// owner_of says which type a line belongs to, when the lines come in order.
func owner_of(before, line string) string {
	switch line[0] {
	case 'T':
		return strings.Split(line, "\t")[1]
	case 'I', 'M', 'D':
		return before
	}
	return ""
}

func is_left_out(path string) bool {
	if strings.Contains(path, "internal/") || strings.HasSuffix(path, "/internal") {
		return true
	}
	for _, l := range left_out {
		if folder, ok := strings.CutSuffix(l, "*"); path == l || ok && strings.HasPrefix(path, folder) {
			return true
		}
	}
	return false
}

// read_history says which Go brought a name, for names that are newer than Go 1.21.
func read_history(dir string) (map[string]int, error) {
	since := map[string]int{}
	name := regexp.MustCompile(`^pkg ([^ ,]+)(?: \([^)]*\))?, (?:func|const|var|type|method \(\*?(\w+)(?:\[[^\]]*\])?\)) (\w+)(?: struct, (\w+))?`)
	for n := 22; ; n++ {
		b, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("go1.%d.txt", n)))
		if err != nil {
			if n == 22 {
				return nil, err
			}
			return since, nil
		}
		for _, line := range strings.Split(string(b), "\n") {
			m := name.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			key := m[1] + "." + m[3]
			if m[2] != "" {
				key = m[1] + "." + m[2] + "." + m[3]
			}
			if m[4] != "" {
				key += "." + m[4]
			}
			if since[key] == 0 {
				since[key] = n
			}
		}
	}
}

// ---- what a package holds ----

type named_interface struct {
	name string
	t    *types.Interface
}

func (w *world) interfaces(paths []string) []named_interface {
	var out []named_interface
	for _, path := range paths {
		scope := w.known[path].types.Scope()
		for _, name := range scope.Names() {
			tn, ok := scope.Lookup(name).(*types.TypeName)
			if !ok || !tn.Exported() || tn.IsAlias() {
				continue
			}
			if n, ok := tn.Type().(*types.Named); !ok || n.TypeParams().Len() > 0 {
				continue
			}
			if i, ok := tn.Type().Underlying().(*types.Interface); ok && i.NumMethods() > 0 && i.IsMethodSet() {
				out = append(out, named_interface{path + "." + name, i})
			}
		}
	}
	return out
}

// describe hands out one line for everything a package offers. The line is what all systems
// have to agree on. The extra part, texts and the like, comes from the first system.
func (w *world) describe(path string, interfaces []named_interface, since map[string]int, line func(extra, line string)) {
	p := w.known[path]
	texts, about := w.read_docs(p, path)
	flags := waiting[path]
	line(about, tabs("P", path, p.types.Name(), flags))
	scope := p.types.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		if !obj.Exported() {
			continue
		}
		key := path + "." + name
		extra := func(key, text string) string { return number(since[key]) + "\t" + text }
		switch obj := obj.(type) {
		case *types.Func:
			sig := obj.Type().(*types.Signature)
			line(w.writes_text(obj, sig)+"\t"+extra(key, texts[name]), tabs("F", name, signature(sig), function_flags(key, obj, sig)))
		case *types.Var:
			line(extra(key, texts[name]), tabs("V", name, type_text(obj.Type())))
		case *types.Const:
			line(extra(key, texts[name]), tabs("C", name, constant_type(obj)))
		case *types.TypeName:
			w.describe_type(path, obj, interfaces, texts, line, extra)
		}
	}
}

func (w *world) describe_type(path string, obj *types.TypeName, interfaces []named_interface, texts map[string]string, line func(extra, line string), extra func(key, text string) string) {
	name := obj.Name()
	key := path + "." + name
	t := types.Unalias(obj.Type())
	n, ok := t.(*types.Named)
	if !ok || n.Obj() != obj {
		if ok && n.TypeParams().Len() == 0 { // type FileInfo = fs.FileInfo
			line(extra(key, texts[name]), tabs("A", name, type_text(n)))
		}
		return
	}
	if n.TypeParams().Len() > 0 {
		return
	}
	under, flags := "", ""
	record, is_struct := t.Underlying().(*types.Struct)
	iface, is_iface := t.Underlying().(*types.Interface)
	switch {
	case is_struct:
		under = "struct"
	case is_iface:
		under = "interface"
		if !iface.IsMethodSet() {
			return
		}
	default:
		under = type_text(t.Underlying())
	}
	if types.Comparable(t) {
		flags += "c"
	}
	pointer := types.NewMethodSet(types.NewPointer(t))
	values := types.NewMethodSet(t)
	if is_struct && is_value(name, record, pointer, values) {
		flags += "v"
	}
	line(extra(key, texts[name]), tabs("T", name, under, flags))
	if len(interfaces) > 0 {
		by_value, by_pointer := []string{}, []string{}
		for _, i := range interfaces {
			if i.name == key {
				continue
			}
			if types.Implements(t, i.t) {
				by_value = append(by_value, i.name)
			} else if !is_iface && types.Implements(types.NewPointer(t), i.t) {
				by_pointer = append(by_pointer, i.name)
			}
		}
		if len(by_value)+len(by_pointer) > 0 {
			w.out_of_band(line, strings.Join(by_value, " "), strings.Join(by_pointer, " "))
		}
	} else {
		w.out_of_band(line, "", "")
	}
	set := pointer
	if is_iface {
		set = values
	}
	for i := 0; i < set.Len(); i++ {
		f, ok := set.At(i).Obj().(*types.Func)
		if !ok || !f.Exported() {
			continue
		}
		sig := f.Type().(*types.Signature)
		if sig.TypeParams().Len() > 0 {
			continue
		}
		flags := function_flags(key+"."+f.Name(), f, sig)
		if !is_iface && values.Lookup(f.Pkg(), f.Name()) == nil && !strings.HasPrefix(flags, "x") {
			flags += "p"
		}
		line(w.writes_text(f, sig)+"\t"+extra(key+"."+f.Name(), texts[name+"."+f.Name()]), tabs("M", f.Name(), signature(sig), flags))
	}
	if is_struct {
		w.describe_fields(key, record, pointer, line, extra)
	}
}

// out_of_band writes the interfaces of a type. They may differ between systems.
func (w *world) out_of_band(line func(extra, line string), by_value, by_pointer string) {
	line(by_value+"\t"+by_pointer, "I")
}

func (w *world) describe_fields(key string, record *types.Struct, methods *types.MethodSet, line func(extra, line string), extra func(key, text string) string) {
	seen := map[string]bool{}
	level := []*types.Struct{record}
	for len(level) > 0 { // fields of what is embedded count too, unless a nearer one has the name
		var next []*types.Struct
		found := map[string]*types.Var{}
		for _, s := range level {
			for i := 0; i < s.NumFields(); i++ {
				f := s.Field(i)
				if !seen[f.Name()] {
					if found[f.Name()] != nil {
						found[f.Name()] = nil
						continue
					}
					found[f.Name()] = f
				}
				if f.Embedded() {
					t := f.Type()
					if p, ok := t.Underlying().(*types.Pointer); ok {
						t = p.Elem()
					}
					if inner, ok := t.Underlying().(*types.Struct); ok {
						next = append(next, inner)
					}
				}
			}
		}
		names := []string{}
		for name, f := range found {
			seen[name] = true
			if f != nil && f.Exported() && methods.Lookup(f.Pkg(), name) == nil {
				names = append(names, name)
			}
		}
		sort.Strings(names)
		for _, name := range names {
			line(extra(key+"."+name, ""), tabs("D", name, type_text(found[name].Type())))
		}
		level = next
		if len(seen) > 2000 {
			return
		}
	}
}

// is_value finds small types that Go programs pass around by value, like time.Time.
// Everything else is made and kept as a pointer.
func is_value(name string, record *types.Struct, pointer, values *types.MethodSet) bool {
	for i := 0; i < pointer.Len(); i++ {
		f := pointer.At(i).Obj()
		if f.Exported() && values.Lookup(f.Pkg(), f.Name()) == nil && !strings.HasPrefix(f.Name(), "Unmarshal") && f.Name() != "GobDecode" && f.Name() != "Scan" {
			return false
		}
	}
	return values.Len() > 0
}

func tabs(parts ...string) string { return strings.Join(parts, "\t") }

func number(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// constant_type says what a constant is when nothing else decides.
func constant_type(obj *types.Const) string {
	b, ok := obj.Type().(*types.Basic)
	if !ok || b.Info()&types.IsUntyped == 0 {
		return type_text(obj.Type())
	}
	switch b.Kind() {
	case types.UntypedBool:
		return "bool"
	case types.UntypedString:
		return "string"
	case types.UntypedInt, types.UntypedRune:
		if _, exact := constant.Int64Val(constant.ToInt(obj.Val())); exact {
			return "int64"
		}
		if _, exact := constant.Uint64Val(constant.ToInt(obj.Val())); exact {
			return "uint64"
		}
	}
	return "float64"
}

// ---- types as text ----

// type_text writes a type like Go does, with the whole path in front of a name.
func type_text(t types.Type) string {
	switch t := t.(type) {
	case *types.Alias:
		if t.Obj().Pkg() == nil { // any
			return t.Obj().Name()
		}
		return type_text(types.Unalias(t))
	case *types.Basic:
		return t.Name()
	case *types.Named:
		name := t.Obj().Name()
		if t.Obj().Pkg() != nil {
			name = t.Obj().Pkg().Path() + "." + name
		}
		if args := t.TypeArgs(); args.Len() > 0 {
			parts := []string{}
			for i := 0; i < args.Len(); i++ {
				parts = append(parts, type_text(args.At(i)))
			}
			name += "[" + strings.Join(parts, ", ") + "]"
		}
		return name
	case *types.Pointer:
		return "*" + type_text(t.Elem())
	case *types.Slice:
		return "[]" + type_text(t.Elem())
	case *types.Array:
		return "[" + strconv.FormatInt(t.Len(), 10) + "]" + type_text(t.Elem())
	case *types.Map:
		return "map[" + type_text(t.Key()) + "]" + type_text(t.Elem())
	case *types.Chan:
		return "chan " + type_text(t.Elem())
	case *types.Signature:
		return "func" + signature(t)
	case *types.TypeParam:
		return "$" + t.Obj().Name()
	case *types.Interface:
		if t.Empty() {
			return "any"
		}
		return "interface"
	case *types.Struct:
		return "struct"
	}
	return "?"
}

func signature(sig *types.Signature) string {
	var b strings.Builder
	if tp := sig.TypeParams(); tp.Len() > 0 {
		parts := []string{}
		for i := 0; i < tp.Len(); i++ {
			parts = append(parts, tp.At(i).Obj().Name()+"="+promise(tp.At(i)))
		}
		b.WriteString("[" + strings.Join(parts, ", ") + "]")
	}
	list := func(vars *types.Tuple, variadic bool) string {
		parts := []string{}
		for i := 0; i < vars.Len(); i++ {
			v := vars.At(i)
			t := type_text(v.Type())
			if variadic && i == vars.Len()-1 {
				t = "..." + strings.TrimPrefix(t, "[]")
			}
			name := v.Name()
			if name == "" {
				name = "_"
			}
			parts = append(parts, name+" "+t)
		}
		return "(" + strings.Join(parts, ", ") + ")"
	}
	b.WriteString(list(sig.Params(), sig.Variadic()))
	b.WriteString(list(sig.Results(), false))
	return b.String()
}

// promise is what a type parameter asks for: o(rdered), k(ey), a(nything), or the shape of a list.
func promise(p *types.TypeParam) string {
	c := p.Constraint()
	if text := types.TypeString(c, nil); text == "cmp.Ordered" {
		return "o"
	} else if text == "comparable" {
		return "k"
	} else if text == "any" {
		return "a"
	}
	if i, ok := c.Underlying().(*types.Interface); ok && i.IsMethodSet() && i.NumMethods() > 0 {
		return type_text(c) // [H hash.Hash]
	}
	if i, ok := c.Underlying().(*types.Interface); ok && i.NumEmbeddeds() == 1 {
		if u, ok := i.EmbeddedType(0).(*types.Union); ok && u.Len() == 1 {
			return type_text(u.Term(0).Type())
		}
	}
	return "?"
}

// ---- texts ----

func (w *world) read_docs(p *pack, path string) (texts map[string]string, about string) {
	texts = map[string]string{}
	if w.system != systems[0] {
		return texts, ""
	}
	reader := new(doc.Package)
	short := func(text string) string {
		s := reader.Synopsis(text)
		if r := []rune(s); len(r) > 140 {
			s = strings.TrimSpace(string(r[:137])) + "..."
		}
		return strings.ReplaceAll(s, "\t", " ")
	}
	for _, f := range p.files {
		if f.Doc != nil {
			if s := short(f.Doc.Text()); s != "" && (about == "" || strings.HasPrefix(s, "Package ")) {
				about = s
			}
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				name := d.Name.Name
				if d.Recv != nil && len(d.Recv.List) == 1 {
					name = receiver_name(d.Recv.List[0].Type) + "." + name
				}
				texts[name] = short(d.Doc.Text())
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						texts[s.Name.Name] = short(first_text(s.Doc, d.Doc))
						if i, ok := s.Type.(*ast.InterfaceType); ok {
							for _, m := range i.Methods.List {
								for _, n := range m.Names {
									texts[s.Name.Name+"."+n.Name] = short(first_text(m.Doc, m.Comment))
								}
							}
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							texts[n.Name] = short(first_text(s.Doc, s.Comment))
							if texts[n.Name] == "" && len(d.Specs) == 1 {
								texts[n.Name] = short(d.Doc.Text())
							}
						}
					}
				}
			}
		}
	}
	return texts, about
}

func first_text(groups ...*ast.CommentGroup) string {
	for _, g := range groups {
		if g != nil {
			return g.Text()
		}
	}
	return ""
}

func receiver_name(x ast.Expr) string {
	switch x := x.(type) {
	case *ast.StarExpr:
		return receiver_name(x.X)
	case *ast.IndexExpr:
		return receiver_name(x.X)
	case *ast.IndexListExpr:
		return receiver_name(x.X)
	case *ast.Ident:
		return x.Name
	}
	return ""
}

// ---- functions that write into the bytes they get ----

type place struct {
	f     *types.Func
	index int
}

// written holds every function input that gets changed: read(p) puts data into p.
// Bytes never change in Geer, so such a function needs another form there.
var written = map[place]bool{}

func is_bytes(t types.Type) bool {
	s, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := s.Elem().Underlying().(*types.Basic)
	return ok && b.Kind() == types.Byte
}

func by_name(f *types.Func, i int) bool {
	params := f.Type().(*types.Signature).Params()
	if i >= params.Len() || !is_bytes(params.At(i).Type()) {
		return false
	}
	name := params.At(i).Name()
	return filler(f) || name == "dst" || name == "out" || name == "buf"
}

// filler finds functions whose name already says that they write. Some do it so far down,
// in the system, that following the code doesn't show it.
func filler(f *types.Func) bool {
	return strings.HasPrefix(f.Name(), "Read") || strings.HasPrefix(f.Name(), "Put") || f.FullName() == "runtime.Stack"
}

func (w *world) follow_writes() {
	type step struct{ from, to place }
	var steps []step
	for _, p := range w.known {
		for _, file := range p.files {
			for _, d := range file.Decls {
				decl, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				f, ok := w.infos.Defs[decl.Name].(*types.Func)
				if !ok {
					continue
				}
				params := f.Type().(*types.Signature).Params()
				for i := 0; i < params.Len(); i++ {
					if !is_bytes(params.At(i).Type()) {
						continue
					}
					here := place{f, i}
					if decl.Body == nil {
						if by_name(f, i) {
							written[here] = true
						}
						continue
					}
					direct, calls := w.changes(decl.Body, params.At(i))
					if direct {
						written[here] = true
					}
					for _, c := range calls {
						steps = append(steps, step{here, c})
					}
				}
			}
		}
	}
	for again := true; again; {
		again = false
		for _, s := range steps {
			if !written[s.from] && w.writes(s.to) {
				written[s.from], again = true, true
			}
		}
	}
}

// writes also answers for functions of an interface, which have a name but no code.
func (w *world) writes(p place) bool {
	if written[p] || filler(p.f) && by_name(p.f, p.index) {
		return true
	}
	recv := p.f.Type().(*types.Signature).Recv()
	return recv != nil && types.IsInterface(recv.Type()) && by_name(p.f, p.index)
}

// changes looks for x[i] = ..., copy(x, ...) and the like, for x and every name that shares its bytes.
func (w *world) changes(body *ast.BlockStmt, input *types.Var) (direct bool, calls []place) {
	mine := map[types.Object]bool{input: true}
	var root func(x ast.Expr) bool
	root = func(x ast.Expr) bool {
		switch x := x.(type) {
		case *ast.Ident:
			return mine[w.infos.Uses[x]] || mine[w.infos.Defs[x]]
		case *ast.SliceExpr:
			return root(x.X)
		case *ast.ParenExpr:
			return root(x.X)
		}
		return false
	}
	for more := true; more; {
		more = false
		ast.Inspect(body, func(n ast.Node) bool {
			if a, ok := n.(*ast.AssignStmt); ok && len(a.Lhs) == len(a.Rhs) {
				for i, r := range a.Rhs {
					if id, ok := a.Lhs[i].(*ast.Ident); ok && root(r) {
						obj := w.infos.Defs[id]
						if obj == nil {
							obj = w.infos.Uses[id]
						}
						if obj != nil && !mine[obj] {
							mine[obj], more = true, true
						}
					}
				}
			}
			return true
		})
	}
	spot := func(x ast.Expr) bool { i, ok := x.(*ast.IndexExpr); return ok && root(i.X) }
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				direct = direct || spot(l)
			}
		case *ast.IncDecStmt:
			direct = direct || spot(n.X)
		case *ast.UnaryExpr:
			if n.Op == token.AND && spot(n.X) && (input.Name() == "dst" || input.Name() == "p" || input.Name() == "out" || input.Name() == "buf") {
				direct = true
			}
		case *ast.CallExpr:
			var callee types.Object
			switch f := ast.Unparen(n.Fun).(type) {
			case *ast.Ident:
				callee = w.infos.Uses[f]
			case *ast.SelectorExpr:
				callee = w.infos.Uses[f.Sel]
			case *ast.IndexExpr:
				if id, ok := f.X.(*ast.Ident); ok {
					callee = w.infos.Uses[id]
				}
			}
			for i, a := range n.Args {
				if !root(a) {
					continue
				}
				switch f := callee.(type) {
				case *types.Builtin:
					direct = direct || i == 0 && (f.Name() == "copy" || f.Name() == "clear")
				case *types.Func:
					calls = append(calls, place{f.Origin(), i})
				}
			}
		}
		return true
	})
	return direct, calls
}

// writes_text lists the inputs of a function that it writes into: "0" or "0 2".
func (w *world) writes_text(f *types.Func, sig *types.Signature) string {
	out := []string{}
	for i := 0; i < sig.Params().Len(); i++ {
		// Following the code also finds functions that only clean up after themselves.
		// So a name has to agree, or a person who has looked at it.
		sure := by_name(f, i) || f.Name() == "ConstantTimeCopy" || f.Name() == "DecryptPKCS1v15SessionKey" && i == 3 || f.Name() == "EncodeRune"
		if sure && w.writes(place{f.Origin(), i}) {
			out = append(out, strconv.Itoa(i))
		}
	}
	return strings.Join(out, " ")
}

// function_flags: f shows what was printed first, b calls back from another place at any
// time, x and a word say why Geer can't offer it.
func function_flags(key string, f *types.Func, sig *types.Signature) string {
	if reason := refused[key]; reason != "" {
		return "x" + reason
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if t := type_text(sig.Params().At(i).Type()); fills_pointer.MatchString(f.Name()) && (t == "any" || t == "[]any") {
			return "xpointer"
		}
	}
	switch key {
	case "time.Sleep", "os.Exit", "fmt.Print", "fmt.Printf", "fmt.Println":
		return "f"
	case "time.AfterFunc":
		return "fb"
	}
	return ""
}
