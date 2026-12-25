package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

// This file is `geer lib`: everything a program can use, without a network or a browser.

func lib_command(args []string) {
	if len(args) > 1 {
		quit(say("Like this: geer lib strings", "Şöyle yaz: geer lib strings"))
	}
	var text string
	found := true
	if len(args) == 0 {
		text = lib_overview()
	} else {
		text, found = lib_about(args[0])
	}
	if !found {
		quit(text)
	}
	fmt.Fprint(os.Stdout, text)
}

// module_names lists the functions of a built-in module, or those without one for "".
func module_names(module string) []string {
	out := []string{}
	for name := range builtins {
		home, short, inside := strings.Cut(name, ".")
		if !inside {
			home, short = "", name
		}
		if home == module {
			out = append(out, short)
		}
	}
	if module == "" {
		out = append(out, "print", "write")
	}
	sort.Strings(out)
	return out
}

// columns writes names side by side and breaks the line in time.
func columns(names []string, before string) string {
	var b strings.Builder
	used := 0
	for i, name := range names {
		if i < len(names)-1 {
			name += ","
		}
		n := utf8.RuneCountInString(name)
		if used > 0 && used+1+n > 76 {
			b.WriteString("\n")
			used = 0
		}
		if used == 0 {
			b.WriteString(before)
			used = utf8.RuneCountInString(before)
		} else {
			b.WriteString(" ")
			used++
		}
		b.WriteString(name)
		used += n
	}
	return b.String() + "\n"
}

func lib_overview() string {
	var b strings.Builder
	b.WriteString(say("Always there:\n", "Her zaman hazır:\n") + columns(module_names(""), "  "))
	b.WriteString(say("\nGeer's own modules:\n", "\nGeer'in kendi modülleri:\n"))
	for _, m := range sorted_modules() {
		if m != "go" {
			fmt.Fprintf(&b, "  %s\n%s", m, columns(module_names(m), "      "))
		}
	}
	b.WriteString(say("\nGo's library, with go. in front, like go.strings.Repeat(\"ab\", 3):\n", "\nGo'nun kütüphanesi, başına go. koyarak, go.strings.Repeat(\"ab\", 3) gibi:\n"))
	for _, p := range sorted_packages() {
		about := strings.TrimPrefix(p.about, "Package "+p.name+" ")
		if r := []rune(about); len(r) > 90 {
			about = string(r[:87]) + "..."
		}
		fmt.Fprintf(&b, "  %-22s %s\n", p.short(), about)
	}
	b.WriteString(say("\nMore about one of them: geer lib web, geer lib strings, geer lib http.Client\n", "\nBiri hakkında daha fazlası: geer lib web, geer lib strings, geer lib http.Client\n"))
	return b.String()
}

func sorted_packages() []*go_package {
	out := []*go_package{}
	for _, p := range golib().packages {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	return out
}

// lib_about explains a module, a package or one name. What it doesn't know it searches for.
func lib_about(name string) (text string, found bool) {
	plain := strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(name), "()"), ".")
	asked_go := strings.HasPrefix(plain, "go.")
	path := strings.Split(strings.ReplaceAll(strings.TrimPrefix(plain, "go."), "/", "."), ".")
	if !asked_go {
		if modules[plain] && plain != "go" {
			text := lib_module(plain)
			if p := golib().find(path); p != nil {
				text += fmt.Sprintf(say("\nGo has a %v too: geer lib go.%v\n", "\nGo'da da %v var: geer lib go.%v\n"), p.short(), p.short())
			}
			return text, true
		}
		if builtins[plain] != nil {
			return lib_builtin(plain), true
		}
	}
	for n := len(path); n > 0; n-- {
		p := golib().find(path[:n])
		if p == nil {
			continue
		}
		rest := path[n:]
		if len(rest) == 0 {
			return lib_package(p), true
		}
		i := p.items[rest[0]]
		if i != nil && i.kind == 'A' {
			if t := golib().find_type(i.text); t != nil {
				i = t
			}
		}
		if i != nil && len(rest) == 2 {
			i = i.members[rest[1]]
		}
		if i != nil && len(rest) <= 2 {
			return lib_item(i), true
		}
	}
	if paths := golib().short[path[0]]; len(path) == 1 && len(paths) > 1 {
		names := []string{}
		for _, p := range paths {
			names = append(names, "go."+strings.ReplaceAll(p, "/", "."))
		}
		return fmt.Sprintf(say("Go has more than one %v:\n", "Go'da birden fazla %v var:\n"), plain) + columns(names, "  "), true
	}
	return lib_search(path[len(path)-1])
}

func lib_module(module string) string {
	var b strings.Builder
	for _, name := range module_names(module) {
		b.WriteString(lib_builtin(module + "." + name))
	}
	return b.String()
}

func lib_builtin(name string) string {
	var b strings.Builder
	for _, s := range builtins[name] {
		if s.value {
			fmt.Fprintf(&b, "  %s\n", name)
			continue
		}
		show := func(t string) string {
			t = strings.ReplaceAll(strings.ReplaceAll(t, "float", "number"), ")->", ") => ")
			return strings.ReplaceAll(t, "maybe<text>", "text or none")
		}
		text := name + "(" + show(strings.Join(s.params, ", ")) + ")"
		if s.result != "none" && s.result != "z" {
			text += " => " + show(s.result)
		}
		fmt.Fprintf(&b, "  %s\n", text)
	}
	return b.String()
}

// usable is false for the few things Geer has no form for.
func usable(i *go_item) bool {
	switch i.kind {
	case 'F', 'M':
		_, reason := (&go_use{item: i, form: i.what(), fill: -1}).plan()
		return reason == ""
	case 'T':
		return i.text == "struct" || i.text == "interface" || geer_type(i.what(), nil) != nil
	case 'A':
		return true
	}
	return geer_type(i.what(), nil) != nil
}

func lib_package(p *go_package) string {
	var b strings.Builder
	fmt.Fprintf(&b, "go.%s\n  %s\n\n", p.short(), p.about)
	types, values, missing := []string{}, []string{}, []string{}
	for _, name := range p.order {
		i := p.items[name]
		switch {
		case !usable(i):
			missing = append(missing, name)
		case i.kind == 'F':
			b.WriteString(lib_line(i))
		case i.kind == 'T' || i.kind == 'A':
			types = append(types, name)
		default:
			values = append(values, name)
		}
	}
	if len(types) > 0 {
		b.WriteString(say("\nTypes, more with geer lib ", "\nTürler, ayrıntısı için geer lib ") + p.short() + "." + types[0] + ":\n" + columns(types, "  "))
	}
	if len(values) > 0 {
		b.WriteString(say("\nValues:\n", "\nDeğerler:\n") + columns(values, "  "))
	}
	if len(missing) > 0 {
		b.WriteString(say("\nWithout a form in Geer:\n", "\nGeer'de karşılığı olmayanlar:\n") + columns(missing, "  "))
	}
	return b.String()
}

// lib_line is one function with its text below it.
func lib_line(i *go_item) string {
	text := "  " + go_usage(i.shown(), &go_use{item: i, form: i.what()}) + "\n"
	if i.about != "" {
		text += "      " + i.about + "\n"
	}
	return text
}

func lib_item(i *go_item) string {
	var b strings.Builder
	switch i.kind {
	case 'F', 'M':
		if _, reason := (&go_use{item: i, form: i.what(), fill: -1}).plan(); reason != "" {
			p := &problem{code: "go-no-" + reason, args: []any{i.full()}}
			pair := messages[p.code]
			return fmt.Sprintf(say(pair[0], pair[1]), i.shown()) + "\n"
		}
		return lib_line(i)
	case 'T':
		fmt.Fprintf(&b, "go.%s\n", i.full())
		if i.about != "" {
			b.WriteString("  " + i.about + "\n")
		}
		if i.text != "interface" && usable(i) {
			start := "go." + i.full() + "()"
			if i.text != "struct" {
				start = "go." + i.full() + "(" + go_type_text(i.what(), nil) + ")"
			}
			b.WriteString(say("\nMake one: ", "\nOluşturmak için: ") + start + "\n")
		}
		fields := false
		for _, name := range go_names(i.members, "D") {
			if m := i.members[name]; usable(m) {
				if !fields {
					fields = true
					b.WriteString(say("\nFields:\n", "\nAlanlar:\n"))
				}
				fmt.Fprintf(&b, "  %s: %s\n", name, go_type_text(m.what(), nil))
			}
		}
		calls := false
		for _, name := range go_names(i.members, "M") {
			if m := i.members[name]; usable(m) {
				if !calls {
					calls = true
					b.WriteString(say("\nFunctions:\n", "\nFonksiyonlar:\n"))
				}
				b.WriteString(strings.Replace(lib_line(m), "  "+m.shown(), "  ."+name, 1))
			}
		}
		return b.String()
	}
	fmt.Fprintf(&b, "  go.%s: %s\n", i.full(), go_type_text(i.what(), nil))
	if i.about != "" {
		b.WriteString("      " + i.about + "\n")
	}
	return b.String()
}

func lib_search(word string) (text string, found bool) {
	word = strings.ToLower(strings.ReplaceAll(word, "_", ""))
	flat := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "_", "")) }
	hits := []string{}
	for name := range builtins {
		if strings.Contains(flat(name), word) {
			hits = append(hits, name)
		}
	}
	sort.Strings(hits)
	for _, p := range sorted_packages() {
		if strings.Contains(flat(p.short()), word) {
			hits = append(hits, "go."+p.short())
		}
		for _, name := range p.order {
			if i := p.items[name]; i.kind != 'C' && strings.Contains(flat(name), word) && usable(i) {
				hits = append(hits, "go."+i.full())
			}
		}
	}
	if len(hits) == 0 || word == "" {
		return fmt.Sprintf(say("Nothing here has %q in its name.\nTo see everything: geer lib", "Adında %q geçen bir şey yok.\nHepsini görmek için: geer lib"), word), false
	}
	more := ""
	if len(hits) > 60 {
		more = fmt.Sprintf(say("and %d more\n", "ve %d tane daha\n"), len(hits)-60)
		hits = hits[:60]
	}
	return say("Found:\n", "Bulunanlar:\n") + columns(hits, "  ") + more, true
}
