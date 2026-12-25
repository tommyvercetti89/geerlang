package main

import (
	"go/ast"
	"go/importer"
	goparser "go/parser"
	gotoken "go/token"
	"go/types"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestBroken damages working programs at random. Geer must answer every one of them
// with a normal message or with Go code that is valid. GEER_FUZZ sets how many it tries.
func TestBroken(t *testing.T) {
	rounds, _ := strconv.Atoi(os.Getenv("GEER_FUZZ"))
	if rounds == 0 {
		rounds = 1500
	}
	var sources []string
	files, _ := filepath.Glob("tests/*.geer")
	more, _ := filepath.Glob("examples/*.geer")
	for _, f := range append(files, more...) {
		b, _ := os.ReadFile(f)
		sources = append(sources, string(b))
	}
	project, names := map[string]string{}, []string{}
	parts, _ := filepath.Glob("tests/files/*.geer")
	for _, f := range parts {
		b, _ := os.ReadFile(f)
		name := strings.TrimSuffix(filepath.Base(f), ".geer")
		project[name] = string(b)
		names = append(names, name)
	}
	r := rand.New(rand.NewSource(int64(rounds)))
	set := gotoken.NewFileSet()
	load := importer.ForCompiler(set, "source", nil)
	passed, failures := 0, 0
	for n := 0; n < rounds && failures < 8; n++ {
		src := ""
		files := map[string]string{}
		read := func(name string) (string, bool) { s, ok := files[name]; return s, ok }
		if n%4 == 0 { // one broken file in a program of several
			for name, text := range project {
				files[name] = text
			}
			name := names[r.Intn(len(names))]
			files[name] = damage(r, []string{files[name], files["main"], files["store"]})
			src = files["main"]
		} else {
			src = damage(r, sources)
		}
		result := make(chan string, 1)
		go func() {
			defer func() {
				if e := recover(); e != nil {
					result <- "crash: " + strings.SplitN(sprint(e), "\n", 2)[0]
				}
			}()
			c, p := compile_all("main", src, read)
			if p != nil {
				if p.line < 1 || strings.Contains(p.text(), "%!") {
					result <- "bad message: " + p.text()
				}
				result <- ""
				return
			}
			result <- "ok" + generate(c)
		}()
		var out string
		select {
		case out = <-result:
		case <-time.After(10 * time.Second):
			t.Fatalf("never finished:\n%s", src)
		}
		if strings.HasPrefix(out, "ok") {
			passed++
			file, err := goparser.ParseFile(set, "main.go", out[2:], 0)
			if err == nil {
				conf := types.Config{Importer: load}
				_, err = conf.Check("main", set, []*ast.File{file}, nil)
			}
			out = ""
			if err != nil {
				out = "bad Go: " + err.Error()
			}
		}
		if out != "" {
			failures++
			dir := filepath.Join(os.TempDir(), "geer_fuzz_"+strconv.Itoa(failures))
			os.MkdirAll(dir, 0o755)
			for name, text := range files {
				os.WriteFile(filepath.Join(dir, name+".geer"), []byte(text), 0o644)
			}
			os.WriteFile(filepath.Join(dir, "main.geer"), []byte(src), 0o644)
			t.Errorf("%s", out)
		}
	}
	t.Logf("%d programs, %d still valid", rounds, passed)
}

func sprint(e any) string {
	if err, ok := e.(error); ok {
		return err.Error()
	}
	if s, ok := e.(string); ok {
		return s
	}
	return "unknown"
}

func damage(r *rand.Rand, sources []string) string {
	lines := strings.Split(sources[r.Intn(len(sources))], "\n")
	other := strings.Split(sources[r.Intn(len(sources))], "\n")
	pieces := []string{"1", "2.5", "\"a\"", "[]", "{}", "xs", "name", "(", ")", "+", "==", "or", "and", "not", "in", "..", ".", ":", "true", "len(xs)", "[1]", "{a: 1}", "-", "/", "print", "return", "0", "none", "&", "<<", "~1", "bytes(\"a\")", "x", "[none]", "\n    .sort()", "fn(x): x", "fn(): none", "= 2", ".wait()", "start(fn(): 1)", "continue", "break", "go.strings.Repeat(\"a\", 2)", "go.time.Now()", "go.time.Second", "go.strings", "go", "go.big.NewInt(3)", ".String()", "go.url.Values()", "go.strings.Builder()", "go.strings.Map(fn(c): c, \"a\")"}
	for k := 1 + r.Intn(3); k > 0; k-- {
		i := r.Intn(len(lines))
		words := strings.Fields(lines[i])
		space := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " "))]
		switch r.Intn(6) {
		case 0:
			lines = append(lines[:i:i], lines[i+1:]...)
		case 1:
			j := r.Intn(len(lines))
			lines[i], lines[j] = lines[j], lines[i]
		case 2:
			lines[i] = other[r.Intn(len(other))]
		case 3:
			if len(words) > 0 {
				words[r.Intn(len(words))] = pieces[r.Intn(len(pieces))]
				lines[i] = space + strings.Join(words, " ")
			}
		case 4:
			if len(words) > 1 {
				a, b := r.Intn(len(words)), r.Intn(len(words))
				words[a], words[b] = words[b], words[a]
				lines[i] = space + strings.Join(words, " ")
			}
		case 5:
			if len(lines[i]) > 0 {
				at := r.Intn(len(lines[i]))
				lines[i] = lines[i][:at] + lines[i][at+1:]
			}
		}
		if len(lines) == 0 {
			return ""
		}
	}
	return strings.Join(lines, "\n")
}
