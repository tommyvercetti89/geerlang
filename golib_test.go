package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// one_use writes a Geer function that uses one thing of Go's library, and says which types
// its inputs have. reason is why Geer doesn't offer it.
func one_use(name string, i *go_item) (src string, types []*typ, reason string) {
	path := "go." + strings.ReplaceAll(i.home.path, "/", ".") + "." + i.name
	inputs := []string{}
	add := func(t *typ) string {
		types = append(types, t)
		inputs = append(inputs, fmt.Sprintf("p%d", len(inputs)))
		return inputs[len(inputs)-1]
	}
	letters := map[string]*typ{"E": int_t, "T": int_t, "E1": int_t, "E2": text_t}
	value := func(f *go_form) string { // an argument of the right kind
		if t := f.under(); t.kind == f_func {
			if back := geer_callback(t, letters); back != nil {
				names := []string{}
				for n := range t.inputs {
					names = append(names, fmt.Sprintf("a%d", n))
				}
				body := "print(1)"
				if r := back.args[len(back.args)-1]; r.kind != k_none {
					body = add(r)
				}
				return "fn(" + strings.Join(names, ", ") + "): " + body
			}
			return "none" // only a function of Go fits there
		}
		if f.is("any") {
			return add(list_of(text_t))
		}
		return add(geer_type(f, letters))
	}
	owner := func() string {
		form := &go_form{kind: f_named, name: i.home.path + "." + i.owner.name}
		form.text = form.name
		if i.owner.text != "interface" && (i.owner.text == "struct" && !strings.Contains(i.owner.flags, "v") || strings.Contains(i.flags, "p")) {
			form = &go_form{kind: f_pointer, elem: form, text: "*" + form.text}
		}
		return add(go_value(form))
	}
	body := ""
	switch i.kind {
	case 'F', 'M':
		u := &go_use{item: i, form: i.what(), fill: -1}
		plan, reason := u.plan()
		if reason != "" {
			return "", nil, reason
		}
		if i.kind == 'M' {
			path = owner() + "." + i.name
		}
		args := []string{}
		for n, in := range plan {
			if n == u.fill {
				args = append(args, add(int_t))
				continue
			}
			args = append(args, value(in.form))
		}
		body = path + "(" + strings.Join(args, ", ") + ")"
		if u.shape != "none" {
			body = "return " + body
		}
	case 'T':
		switch under := i.what(); {
		case under.text == "interface":
			return "", nil, "make"
		case under.text == "struct":
			body = "return " + path + "()"
		case geer_type(under, nil) == nil:
			return "", nil, "type"
		default:
			body = "return " + path + "(" + value(under) + ")"
		}
	case 'D':
		if geer_type(i.what(), nil) == nil {
			return "", nil, "type"
		}
		self := owner()
		path = self + "." + i.name
		if real(types[0]).native.kind == f_pointer {
			body = path + " = " + value(i.what()) + "\n    "
		}
		body += "return " + path
	default:
		if geer_type(i.what(), nil) == nil {
			return "", nil, "type"
		}
		body = "return " + path
	}
	return "fn " + name + "(" + strings.Join(inputs, ", ") + "):\n    " + body + "\n", types, ""
}

// Everything `geer lib` offers has to compile, on every system Geer builds for.
func TestGoLibrary(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles all of Go's library")
	}
	var items []*go_item
	for _, p := range golib().packages {
		for _, name := range p.order {
			if i := p.items[name]; i.kind != 'A' {
				items = append(items, i)
				for _, m := range i.order {
					items = append(items, i.members[m])
				}
			}
		}
	}
	dir := os.Getenv("KEEP") // a folder to look at the code when something is wrong
	if dir == "" {
		dir = t.TempDir()
	}
	for _, folder := range []string{"rt", "rt/web", "rt/net", "rt/json"} {
		files, _ := filepath.Glob(folder + "/*.go")
		os.MkdirAll(filepath.Join(dir, folder), 0o755)
		for _, f := range files {
			if b, err := os.ReadFile(f); err == nil && !strings.HasSuffix(f, "_test.go") {
				os.WriteFile(filepath.Join(dir, f), b, 0o644)
			}
		}
	}
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module geer\n\ngo 1.21\n"), 0o644)
	refused, offered := map[string]int{}, 0
	for n := 0; len(items) > 0; n++ {
		some := items[:min(len(items), 1500)]
		items = items[len(some):]
		app := filepath.Join(dir, fmt.Sprintf("app%d", n))
		os.MkdirAll(app, 0o755)
		os.WriteFile(filepath.Join(app, "main.go"), []byte(uses(t, some, refused, &offered)), 0o644)
	}
	t.Logf("%d offered, refused: %v", offered, refused)
	if offered < 10_000 {
		t.Errorf("only %d things are left of Go's library", offered)
	}
	for _, system := range []string{"linux", "windows", "darwin"} {
		cmd := exec.Command("go", "build", "-gcflags=-e", "./...")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOARCH=amd64", "GOOS="+system)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %.6000s", system, out)
		}
	}
}

// uses makes one program that has a function for each of the items.
func uses(t *testing.T, items []*go_item, refused map[string]int, offered *int) string {
	var src strings.Builder
	var types [][]*typ
	var kept []*go_item
	for _, i := range items {
		code, ts, reason := one_use(fmt.Sprintf("use%d", len(kept)), i)
		if reason != "" {
			refused[reason]++
			continue
		}
		*offered++
		src.WriteString(code)
		types = append(types, ts)
		kept = append(kept, i)
	}
	units := load_units("main", src.String(), func(string) (string, bool) { return "", false })
	c := check(units)
	u := units[0]
	for n, i := range kept {
		func() {
			defer func() {
				if r := recover(); r != nil {
					p, ok := r.(*problem)
					if !ok {
						panic(fmt.Sprint(i.full(), ": ", r))
					}
					t.Errorf("%s: %s", i.full(), p.text())
				}
			}()
			c.v, c.flow, c.stack, c.inner = u.top, flow{set: map[string]bool{}}, []*version{u.top}, nil
			c.call_function(u.prog.fns[fmt.Sprintf("use%d", n)], types[n], nil, 1)
		}()
	}
	if t.Failed() {
		t.FailNow()
	}
	for i := 0; i < len(c.later); i++ {
		c.later[i]()
	}
	return generate(c)
}
