package main

// reader finds the file with a module's name, next to the main file.
type reader func(name string) (src string, found bool)

// load_units reads the main file and every file it uses, directly or through others.
// A file comes after the files it uses, because that is the order they run in.
func load_units(name, src string, read reader) []*unit {
	known := map[string]*unit{}
	var order []*unit
	var add func(name, src string, main bool) *unit
	add = func(name, src string, main bool) *unit {
		u := &unit{name: name, main: main, uses: map[string]*unit{}}
		known[name] = u
		u.prog = parse_unit(u, src)
		for _, other := range outside_names(u.prog) {
			if known[other] == nil {
				text, found := read(other)
				if !found {
					continue
				}
				add(other, text, false)
			}
			u.uses[other] = known[other]
		}
		u.index = len(order)
		order = append(order, u)
		return u
	}
	add(name, src, true)
	return order
}

func parse_unit(u *unit, src string) *program {
	defer in_file(u)
	prog := parse(src)
	for _, f := range prog.order {
		f.unit = u
	}
	return prog
}

// in_file adds the file to a problem on its way up.
func in_file(u *unit) {
	if r := recover(); r != nil {
		if p, ok := r.(*problem); ok && p.file == "" {
			p.file = u.label()
		}
		panic(r)
	}
}

// outside_names lists every name used like name.something that this file does not define.
func outside_names(prog *program) []string {
	own := map[string]bool{}
	collect_names(prog.body, own)
	for _, f := range prog.order {
		for _, p := range f.params {
			own[p] = true
		}
		for n := range f.locals {
			own[n] = true
		}
	}
	var out []string
	for _, name := range lambda_names(prog.body) {
		own[name] = true
	}
	for _, f := range prog.order {
		for _, name := range lambda_names(f.body) {
			own[name] = true
		}
	}
	look := func(x expr) {
		if f, ok := x.(*field_expr); ok {
			if n, ok := f.x.(*name_expr); ok && !own[n.name] && !modules[n.name] {
				own[n.name] = true
				out = append(out, n.name)
			}
		}
	}
	walk_block(prog.body, look)
	for _, f := range prog.order {
		walk_block(f.body, look)
	}
	return out
}
