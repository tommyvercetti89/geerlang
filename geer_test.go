package main

import (
	"archive/zip"
	"bufio"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Each case is a wrong program, the line of the mistake and the code of the message.
var mistakes = []struct {
	src  string
	line int
	code string
}{
	{"score = 1\nprint(scroe)", 2, "unknown-near"},
	{"prnt(1)", 1, "unknown-builtin"},
	{"print(zzzzz)", 1, "unknown"},
	{"x = upper(\"a\")", 1, "in-module"},
	{"if 1 < 2\n    print(1)", 1, "missing-colon"},
	{"x = 1\nif x = 1:\n    print(1)", 2, "single-equals"},
	{"while true:\n    print(1)", 1, "foreign"},
	{"while (true):\n    print(1)", 1, "foreign"},
	{"def f():\n    print(1)", 1, "foreign"},
	{"if true:\n    print(1)\nelif false:\n    print(2)", 3, "foreign"},
	{"import os", 1, "no-import"},
	{"let x = 1", 1, "no-var"},
	{"print \"a\"", 1, "print-parens"},
	{"x = None", 1, "foreign"},
	{"x = True", 1, "foreign"},
	{"for i in range(3):\n    print(i)", 1, "range-python"},
	{"n = 3\nfor i in range(1, n):\n    print(i)", 2, "range-python"},
	{"for d in range 1..99:\n    print(d)", 1, "range-spare"},
	{"for d in range (1..99):\n    print(d)", 1, "range-spare"},
	{"xs = [1]\nfor d in range 0..len(xs):\n    print(d)", 2, "range-spare"},
	{"xs = range 5\nprint(xs)", 1, "range-python"},
	{"for i in range(9, 0, -1):\n    print(i)", 1, "no-range"},
	{"for i in range():\n    print(i)", 1, "no-range"},
	{"for i in range(0):\n    print(i)", 1, "no-range"},
	{"x = range", 1, "no-range"},
	{"range = 1..3\nfor i in range:\n    print(i)", 0, ""},
	{"fn range(a):\n    return 1..a\nfor i in range(3):\n    print(i)", 0, ""},
	{"for i in 3:\n    print(i)", 1, "loop-number"},
	{"if true:\n    continue", 2, "loop-only"},
	{"continue = 1", 1, "loop-only"},
	{"for i in 1..3:\n    if i == 2:\n        x = 1\n    else:\n        break\n    print(x)\nprint(x)", 7, "maybe-unset"},
	{"x = (1 + 2\nprint(x)", 1, "never-closed"},
	{"x = 1)", 1, "never-opened"},
	{"x = [1, 2)", 1, "wrong-close"},
	{"x = \"abc\nprint(x)", 1, "text-never-ends"},
	{"x = “abc”", 1, "curly-quote"},
	{"if true:\n    x = 1\n\ty = 2", 3, "mixed-indent"},
	{"if true:\n        x = 1\n    y = 2", 3, "bad-dedent"},
	{"x = 1\n    y = 2", 2, "odd-indent"},
	{"if true:\nprint(1)", 1, "empty-block"},
	{"x = 1\nx = \"a\"", 2, "type-change"},
	{"print(\"a\" + 1)", 1, "text-plus"},
	{"print(\"a\" - 1)", 1, "math-on"},
	{"print(1 == \"1\")", 1, "never-equal"},
	{"print(1 < \"1\")", 1, "cant-compare"},
	{"x = 1\ny = x or 2", 2, "or-nothing"},
	{"x = int(\"1\") or \"a\"", 1, "or-mix"},
	{"if 1:\n    print(1)", 1, "not-bool"},
	{"x = [1, \"a\"]", 1, "list-mix"},
	{"x = [1]\nx.append(\"a\")", 2, "list-mix"},
	{"x = [2, 1]\nx.sort()", 2, "unused-result"},
	{"x = 1\nx + 1", 2, "does-nothing"},
	{"x = 1\nx == 2", 2, "lonely-equals"},
	{"if 1 < 2:\n    x = 1\nprint(x)", 3, "maybe-unset"},
	{"for i in 1..3:\n    print(i)\nprint(i)", 3, "loop-ended"},
	{"x = none + 1", 1, "none-use"},
	{"x = [1]\n    .srt()", 2, "unknown-builtin"},
	{"x = 1\n    y = 2", 2, "odd-indent"},
	{"x = [1]\n    ..3", 2, "odd-indent"},
	{".sort()", 1, "surprise"},
	{"fn f(n):\n    if n > 1: return\n    return none\nx = f(1)", 2, "return-bare"},
	{"fn f(n):\n    if n > 9: return 1 + f(n - 1)\n    if n > 5: return 2.5 + f(n - 1)\n    return 1\nprint(f(10))", 0, ""},
	{"xs = []\nx = xs.pop() or 1\ny = x + 1\nx = 2.5\nprint(x, y)", 0, ""},
	{"print(regex.test(\"a\", \"[0-9]{3}\"))", 1, "pattern-braces"},
	{"x = \"\\d\"", 1, "bad-escape"},
	{"x = r\"abc", 1, "text-never-ends"},
	{"web.serve(80, 5)", 1, "wants-function"},
	{"fn h(r): return r.paht()\nweb.serve(80, h)", 1, "unknown-builtin"},
	{"f = fn(x): x", 1, "lambda-place"},
	{"fn g(f): return f(1)\nprint(g(fn(x): x))", 2, "lambda-place"},
	{"print([1].map(fn(x, y): x))", 1, "lambda-count"},
	{"print([1].map(fn(x): print(x)))", 1, "callback-result"},
	{"print([1].filter(fn(x): x))", 1, "callback-result"},
	{"print([1].map(fn(x):\n    x))", 0, ""},
	{"print([1].map(fn(x): y))", 1, "unknown"},
	{"xs = [1].map(fn(x): x)\nprint(x)", 2, "unknown"},
	{"fn f(a = 1, b):\n    print(a)", 1, "default-order"},
	{"fn f(a = len(\"x\")):\n    print(a)", 1, "default-literal"},
	{"fn f(a, b = 1): return a\nprint(f())", 2, "arg-range"},
	{"fn f(a, b = 1): return a\nprint(f(1, 2, 3))", 2, "arg-range"},
	{"fn never(): return [1].map(fn(k): k + zz)", 1, "unknown"},
	{"fn f():\n    print(1)\nstart(f, 1)", 3, "arg-count"},
	{"fn f(a):\n    print(a)\nx = [1].together(f)", 3, "gives-nothing"},
	{"fn f(a):\n    print(a)\nx = [1].map(f)", 3, "callback-result"},
	{"start(1)", 1, "wants-function"},
	{"s = net.listen(0)\ns.send(\"a\")", 2, "unknown-in-module"},
	{"c = net.connect(\"a\", 1)\nc.send(5)", 2, "wants-text"},
	{"c = net.connect(\"a\", 1)\nprint(c.reed())", 2, "unknown-builtin"},
	{"c = net.connect(\"a\", 1)\nprint(c + 1)", 2, "math-on"},
	{"print(socket.read())", 1, "no-file"},
	{"x = net.connect(\"a\", 1) or print(1)", 1, "gives-nothing"},
	{"x = bytes(\"a\") + \"b\"", 1, "bytes-plus"},
	{"x = 1.5 & 2", 1, "bits-on"},
	{"x = ~1.5", 1, "bits-on"},
	{"b = bytes(\"a\")\nb[0] = 1", 2, "bytes-fixed"},
	{"b = bytes(\"a\")\nprint(b.upper())", 2, "unknown-in-module"},
	{"b = bytes(\"a\")\nprint(b.hexx())", 2, "unknown-builtin"},
	{"b = bytes(\"a\")\nb.hex()", 2, "unused-result"},
	{"print(\"a\" in bytes(\"abc\"))", 1, "never-in"},
	{"print(bytes(\"a\") == \"a\")", 1, "never-equal"},
	{"x = 1 &", 1, "ends-early"},
	{"xs = [1]\nxs.append(none)", 2, "list-mix"},
	{"u = {age: 1}\nu.age = \"a\"", 2, "field-mix"},
	{"xs = [{a: 1}, {a: \"b\"}]", 1, "list-mix"},
	{"if none:\n    print(1)", 1, "none-use"},
	{"x = 1\nfor x in [\"a\"]:\n    print(x)", 2, "type-change"},
	{"print(x)\nx = 1", 1, "used-before"},
	{"n = 0\nfn f():\n    n += 1\nf()", 3, "global-change"},
	{"n = 0\nfn f():\n    n = n + 1\nf()", 3, "global-change"},
	{"fn f():\n    print(n)\nif 1 < 2:\n    n = 1\nf()", 5, "early-use"},
	{"fn f(n):\n    if n > 1:\n        return 1\nprint(f(2))", 1, "missing-return"},
	{"fn f(n):\n    if n > 1:\n        return 1\n    return \"a\"\nprint(f(2))", 4, "return-mix"},
	{"fn f(a, b):\n    return a\nprint(f(1))", 3, "arg-count"},
	{"fn f():\n    print(1)\nx = f()", 3, "gives-nothing"},
	{"fn f():\n    print(oops)\n", 2, "unknown"},
	{"fn f():\n    print(1)\nf", 3, "needs-parens"},
	{"x = len(1)", 1, "builtin-wrong"},
	{"x = len()", 1, "builtin-count"},
	{"print(text.upper(1))", 1, "wants-text"},
	{"xs = [1]\nprint(xs[1.5])", 2, "index-kind"},
	{"xs = [1]\nprint(random(1, 2.5))", 2, "wants-whole"},
	{"u = {name: \"a\"}\nprint(u.nme)", 2, "field-near"},
	{"u = {name: \"a\"}\nprint(u.height)", 2, "field-missing"},
	{"u = {name: \"a\"}\nprint(u[\"name\"])", 2, "record-index"},
	{"m = {\"a\": 1}\nprint(m.a)", 2, "map-dot"},
	{"s = \"abc\"\ns[0] = \"x\"", 2, "text-fixed"},
	{"xs = [1, 2, 3]\nprint(xs[0:1])", 2, "colon-slice"},
	{"xs = [x for x in 1..3]", 1, "no-comprehension"},
	{"break", 1, "loop-only"},
	{"return 1", 1, "return-outside"},
	{"if true:\n    fn f():\n        print(1)", 2, "nested-fn"},
	{"x = 1;", 1, "no-semicolon"},
	{"a = b = 1", 1, "chain-assign"},
	{"a, b = 1, 2", 1, "many-assign"},
	{"1 = 2", 1, "cant-assign"},
	{"x = true && false", 1, "foreign"},
	{"x = 1\nx++", 2, "foreign"},
	{"print(\"{}\")", 1, "empty-hole"},
	{"print(\"{1 2}\")", 1, "bad-hole"},
	{"print(\"{\")", 1, "hole-never-closed"},
	{"xs = []\nprint(xs[0][0])", 2, "unknown-yet"},
	{"d = json.parse(\"1\")\nprint(d + 1)", 2, "math-data"},
	{"t = \" a \"\nprint(t.strip())", 2, "foreign"},
	{"print(math.squirt(2))", 1, "unknown-builtin"},
	{"print(math.pi())", 1, "no-parens"},
	{"x = file", 1, "module-value"},
	{"x = len", 1, "builtin-value"},
	{"xs = [{a: 1}]\nprint(xs.sort())", 2, "no-order"},
	{"x = 5\nx(1)", 2, "not-a-function"},
	{"fn f(x):\n    return f([x])\nprint(f(1))", 1, "too-many-versions"},
	{"xs = []\nxs.append(xs)", 2, "list-mix"},
	{"x = 99999999999999999999", 1, "huge-number"},
	{"x = 12abc", 1, "bad-number"},
	{"print(\"a\" in [1])", 1, "never-in"},
	{"x = 1 +", 1, "ends-early"},
	{"x = @", 1, "surprise"},
	{"x = {name: 1, \"b\": 2}", 1, "mixed-braces"},
	{"x = 1 if true else 2", 1, "surprise"},
	{"x = {[1]: 2}", 1, "key-kind"},
	{"fn f():\n    print(1)\nf = 2", 3, "fn-name-taken"},
	{"class Dog:\n    x = 1", 1, "no-class"},
	{"for x in 1..3:\n    pass", 2, "no-pass"},
	{"print(go.strings.to_upper(\"a\"))", 1, "go-name-near"},
	{"print(go.strings.Zzzzzz(\"a\"))", 1, "go-name"},
	{"print(go.strngs.Repeat(\"a\", 2))", 1, "go-package-near"},
	{"print(go.zzzzzzzzz.Repeat(\"a\", 2))", 1, "go-package"},
	{"print(go.rand.IntN(5))", 1, "go-which"},
	{"print(go.math.rand.v2.IntN(5))", 0, ""},
	{"print(go.strings)", 1, "go-package-value"},
	{"print(go.Println(1))", 1, "go-no-package"},
	{"x = go", 1, "module-value"},
	{"x = go.strings.ToUpper", 1, "needs-parens"},
	{"go.strings.ToUpper(\"a\")", 1, "unused-result"},
	{"print(go.strings.Repeat(\"a\"))", 1, "builtin-count"},
	{"print(go.strings.Repeat(\"a\", \"b\"))", 1, "bad-arg"},
	{"print(go.strings.Repeat(\"a\", 1.5))", 1, "wants-whole"},
	{"print(go.strings.Map(5, \"a\"))", 1, "wants-function"},
	{"print(go.strings.Map(fn(c): \"b\", \"a\"))", 1, "callback-result"},
	{"print(go.hmac.New(go.strings.ToUpper, \"a\"))", 1, "go-function"},
	{"print(go.math.Pi())", 1, "no-parens"},
	{"go.math.Pi = 3", 1, "go-name-set"},
	{"go.json.Unmarshal(\"1\", 2)", 1, "go-no-pointer"},
	{"go.sort.Slice([1], fn(a, b): a < b)", 1, "go-no-sort"},
	{"go.runtime.Goexit()", 1, "go-no-exit"},
	{"print(go.time.After(5))", 1, "go-no-type"},
	{"go.hex.Encode(\"a\", \"b\")", 1, "go-no-bytes"},
	{"x = go.io.Reader()", 1, "go-no-make"},
	{"x = go.http.Client(5)", 1, "go-make-record"},
	{"x = go.http.Client({Timout: 5})", 1, "go-name-near"},
	{"x = go.sync.Mutex({a: 1})", 1, "go-no-fields"},
	{"x = go.net.IP(\"1.2.3.4\")", 1, "bad-arg"},
	{"c = go.exec.Command(\"a\")\nc.Args.append(\"b\")", 2, "go-copy"},
	{"c = go.exec.Command(\"a\")\nc.Args[0] = \"b\"", 2, "go-copy"},
	{"c = go.exec.Command(\"a\")\nc.Args = c.Args + [\"b\"]", 0, ""},
	{"c = go.exec.Command(\"a\")\nc.Path = 5", 2, "bad-arg"},
	{"c = go.exec.Command(\"a\")\nc.Run = 5", 2, "go-method-set"},
	{"c = go.exec.Command(\"a\")\nprint(c.run())", 2, "go-name-near"},
	{"p = go.image.Pt(1, 2)\np.X = 5", 2, "go-value-set"},
	{"print(go.time.Now() + 1)", 1, "math-on"},
	{"print(go.url.Values() == go.url.Values())", 1, "go-no-equal"},
	{"x = 1\nx = go.time.Second", 0, ""},
	{"x = go.time.Second\nx = \"a\"", 2, "type-change"},
	{"go = {strings: 5}\nprint(go.strings)", 0, ""},
	{"fn go(): return 5\nprint(go(), go.strings.ToLower(\"A\"))", 0, ""},
	{"print(stats.mean([\"a\"]))", 1, "builtin-wrong"},
	{"print(csv.txt([[1]]))", 1, "unknown-builtin"},
	{"a = web.request(\"GET\", \"x\")\nprint(a.statuss())", 2, "unknown-builtin"},
	{"", 0, ""},
	{"# only a comment", 0, ""},
}

func TestMistakes(t *testing.T) {
	for _, m := range mistakes {
		_, p := compile(m.src)
		if p == nil {
			if m.code != "" {
				t.Errorf("%q: expected %s, but it passed", m.src, m.code)
			}
			continue
		}
		if p.code != m.code || p.line != m.line {
			t.Errorf("%q: expected %s on line %d, got %s on line %d", m.src, m.code, m.line, p.code, p.line)
		}
	}
}

func TestMessages(t *testing.T) {
	defer func() { lang = "en" }()
	for _, m := range mistakes {
		_, p := compile(m.src)
		if p == nil {
			continue
		}
		for _, lang = range []string{"en", "tr"} {
			text := p.text()
			if strings.Contains(text, "%!") || strings.Count(text, "\n") > 2 {
				t.Errorf("bad message for %s: %s", p.code, text)
			}
			if os.Getenv("SHOW") != "" {
				fmt.Printf("--- %s\n%s\n", p.code, text)
			}
		}
	}
}

var (
	geer_once sync.Once
	geer_bin  string
	geer_fail string
)

// geer builds the compiler once for all tests.
func geer(t *testing.T) string {
	geer_once.Do(func() {
		dir, err := os.MkdirTemp("", "geer_test")
		if err != nil {
			geer_fail = err.Error()
			return
		}
		geer_bin = filepath.Join(dir, "geer"+exe(runtime.GOOS))
		if out, err := exec.Command("go", "build", "-o", geer_bin, ".").CombinedOutput(); err != nil {
			geer_fail = err.Error() + "\n" + string(out)
			return
		}
		// Gets the engine ready, so that no test sees the note about the first run.
		if out, err := exec.Command(geer_bin, "doctor").CombinedOutput(); err != nil {
			geer_fail = err.Error() + "\n" + string(out)
		}
	})
	if geer_fail != "" {
		t.Fatal(geer_fail)
	}
	return geer_bin
}

func TestMain(m *testing.M) {
	code := m.Run()
	if geer_bin != "" {
		os.RemoveAll(filepath.Dir(geer_bin))
	}
	os.Exit(code)
}

// Every tests/x.geer has to print exactly what tests/x.out holds.
func TestPrograms(t *testing.T) {
	bin := geer(t)
	files, _ := filepath.Glob("tests/*.geer")
	folders, _ := filepath.Glob("tests/*/main.geer")
	for _, f := range append(files, folders...) {
		cmd := exec.Command(bin, "run", f)
		cmd.Env = append(os.Environ(), "GEER_LANG=en")
		got, _ := cmd.CombinedOutput()
		want, err := os.ReadFile(strings.TrimSuffix(f, ".geer") + ".out")
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != strings.ReplaceAll(string(want), "\r\n", "\n") {
			t.Errorf("%s printed:\n%s", f, got)
		}
	}
}

// Failures while running have to name the right line.
func TestFailures(t *testing.T) {
	bin := geer(t)
	cases := []struct{ src, want string }{
		{"xs = [1, 2, 3]\nprint(1)\nprint(xs[5])", "1\nLine 3: this list has 3 items, but you asked for number 5."},
		{"fn twice(x): return 2 * x\nr = none\nr = {f: twice}\nr = none\nprint(r.f(4))", "Line 5: r is none here"},
		{"x = 5\ny = 0\nprint(x / y)", "Line 3: this divides by zero."},
		{"x = 9223372036854775807\nx += 1", "Line 2: this number got too big."},
		{"x = 9223372036854775807\nx = x * 3", "Line 2: this number got too big."},
		{"fn f(n):\n    return f(n + 1)\nprint(f(1))", "Line 2: this function keeps calling itself"},
		{"m = {\"a\": 1}\n\nprint(m[\"b\"])", "Line 3: there is no \"b\" in this map."},
		{"x = int(\"abc\")", "Line 1: \"abc\" is not a number."},
		{"fn f(xs):\n    return xs[0]\n\nxs = [1]\nxs.pop()\nprint(f(xs))", "Line 2: this list is empty"},
		{"n = {v: 1, next: none}\nprint(n.next.v)", "Line 2: n.next is none here"},
		{"x = none\nx = 1\nx = none\nprint(x + 1)", "Line 4: x is none here"},
		{"fn f(x):\n    return x.len()\n\nxs = [\"a\", none]\nfor x in xs:\n    print(f(x))", "1\nLine 2: x is none here"},
		{"a = {n: none}\na.n = a\nprint(json.text(a))", "Line 3: these records lead back"},
		{"b = bytes([1])\nprint(b[4])", "Line 2: there are 1 bytes here"},
		{"print(text(bytes([200, 1])))", "Line 1: these bytes are not readable text"},
		{"x = bytes([256])", "Line 1: 256 doesn't fit in a byte"},
		{"x = 5 << 62", "Line 1: this number got too big"},
		{"x = 1 << -1", "Line 1: -1 can't be negative"},
		{"s = net.listen(0)\nt = net.listen(s.port())", "Line 2: port "},
		{"s = net.listen(0)\np = s.port()\ns.close()\nc = net.connect(\"127.0.0.1\", p)", "Line 4: 127.0.0.1:"},
		{"s = net.listen(0)\ns.timeout(0.05)\ns.accept()", "Line 3: nothing arrived in 0.05 seconds."},
		{"u = net.udp()\nu.reply(\"a\")", "Line 2: there is nobody to reply to yet"},
		{"c = net.connect(\"nowhere.invalid\", 80)", "Line 1: I couldn't find an address for \"nowhere.invalid\"."},
		{"fn bad(x):\n    fail(\"no {x}\")\n\n[1, 2].together(bad)", "Line 2: no 1"},
		{"fn bad():\n    time.sleep(0.01)\n    fail(\"alone\")\nstart(bad)\nprint(\"ok\")", "ok\nLine 3: alone"},
		{"fn bad():\n    fail(\"later\")\nt = start(bad)\ntime.sleep(0.01)\nt.wait()", "Line 2: later"},
		{"fail(\"stop\")", "Line 1: stop"},
		{"x = file.read(\"nope.txt\")", "Line 1: I can't find the file \"nope.txt\"."},
		{"if 1 > 2:\n    print(1)\nelse if [1][3] == 2:\n    print(2)", "Line 3: this list has 1 item,"},
		{"d = json.parse(\"[1\")", "Line 1: this isn't valid JSON"},
		{"x = go.strconv.Atoi(\"12x\")", "Line 1: Go says: strconv.Atoi"},
		{"\nx = go.strings.Repeat(\"a\", -1)", "Line 2: Go stopped this call: strings: negative"},
		{"x = go.os.Open(\"nope.txt\")", "Line 1: I can't find the file \"nope.txt\"."},
		{"r = go.pem.Decode(\"a\")\nprint(r.p.Type)", "Line 2: there is nothing behind this Go value"},
		{"r = go.bufio.NewReader(\"\")\nprint(r.ReadString(\"\\n\"))", "Line 2: there is nothing left to read"},
		{"print(go.strings.Map(fn(c): 99999999999, \"a\"))", "Line 1: 99999999999 doesn't fit into the int32"},
		{"print(go.strconv.FormatUint(-1, 10))", "Line 1: -1 doesn't fit into the uint64"},
		{"print(go.unicode.IsUpper(\"AB\"))", "Line 1: this needs exactly one character, not \"AB\"."},
		{"print(go.math.MaxUint64 + 1)", "Line 1: this number got too big"},
		{"fn look(p, e, t):\n    fail(\"at {p}\")\ngo.filepath.WalkDir(\".\", look)", "Line 2: at ."},
		{"fn walk(): go.filepath.WalkDir(\".\", fn(p, e, t): fail(\"task\"))\nstart(walk).wait()", "Line 1: task"},
		{"csv.parse(\"a\\n\\\"b\") or fail(error())", "Line 1: line 2 of this table is broken"},
		{"x = csv.maps(\"a,a\")", "Line 1: two columns of this table are called \"a\"."},
		{"x = zip.unpack(bytes(\"a\"))", "Line 1: these bytes were not made by zip.pack"},
		{"x = zip.list(\"nope.zip\")", "Line 1: I can't find the file \"nope.zip\"."},
		{"x = url.parse(\"http://\")", "Line 1: \"http://\" is not a web address"},
		{"x = stats.deviation([1])", "Line 1: stats.deviation needs at least 2 numbers, but the list has 1."},
		{"x = stats.correlation([1, 1], [1, 2])", "Line 1: all numbers in one of the lists are the same"},
	}
	dir := t.TempDir()
	var group sync.WaitGroup
	seats := make(chan bool, runtime.NumCPU())
	for i, c := range cases {
		i, c := i, c
		group.Add(1)
		go func() {
			defer group.Done()
			seats <- true
			defer func() { <-seats }()
			f := filepath.Join(dir, fmt.Sprintf("f%d.geer", i))
			os.WriteFile(f, []byte(c.src), 0o644)
			cmd := exec.Command(bin, "run", f)
			cmd.Env = append(os.Environ(), "GEER_LANG=en")
			got, err := cmd.CombinedOutput()
			if err == nil || !strings.HasPrefix(string(got), c.want) {
				t.Errorf("%q gave:\n%s", c.src, got)
			}
		}()
	}
	group.Wait()
}

// Every Geer example in the documents has to be a valid program.
func TestDocuments(t *testing.T) {
	for _, f := range []string{"README.md", "REHBER.md", "docs/learn.md", "docs/ogren.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		blocks := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "```geer\n")
		for _, block := range blocks[1:] {
			src := block[:strings.Index(block, "```")]
			if _, p := compile(src); p != nil {
				t.Errorf("%s: %s\n%s", f, p.text(), src)
			}
		}
	}
}

// Problems in a program of several files have to name the right file.
func TestFiles(t *testing.T) {
	files := map[string]string{
		"good":    "total = 5\nfn twice(x):\n    return x * 2\n",
		"broken":  "x = 1\nif x\n    print(x)\n",
		"wrong":   "fn join_up(x):\n    y = 1\n    return x + \"a\"\n",
		"unused":  "fn never():\n    print(oops)\n",
		"late":    "print(early.shout())\nword = \"hi\"\n",
		"early":   "fn shout():\n    return late.word\n",
		"sorting": "fn order(xs):\n    return xs.sort()\n",
	}
	read := func(name string) (string, bool) { s, ok := files[name]; return s, ok }
	cases := []struct {
		src, file string
		line      int
		code      string
	}{
		{"print(good.twice(good.total))", "", 0, ""},
		{"print(good.twise(1))", "", 1, "unknown-builtin"},
		{"print(good.zzz)", "", 1, "unknown-in-module"},
		{"good.total = 3", "", 1, "file-assign"},
		{"print(good.total())", "", 1, "no-parens"},
		{"print(good.twice(1, 2))", "", 1, "arg-count"},
		{"x = good", "", 1, "unknown"},
		{"print(nofile.run())", "", 1, "no-file"},
		{"print(nofile.size)", "", 1, "no-file"},
		{"\nbroken.run()", "broken", 2, "missing-colon"},
		{"print(wrong.join_up(1))", "wrong", 3, "text-plus"},
		{"print(unused.never)", "", 1, "x"},
		{"late.word.len()", "early", 2, "used-before"},
		{"print(sorting.order([{a: 1}]))", "sorting", 2, "no-order"},
		{"good = {total: 1}\nprint(good.total)", "", 0, ""},
	}
	for _, c := range cases {
		_, p := compile_all("start", c.src, read)
		if p == nil {
			p = &problem{}
		}
		if c.code == "x" { // any answer is fine as long as there is one
			continue
		}
		if p.code != c.code || p.line != c.line || p.file != c.file {
			t.Errorf("%q: expected %s in %q line %d, got %s in %q line %d", c.src, c.code, c.file, c.line, p.code, p.file, p.line)
		}
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "deep.geer"), []byte("\nfn dig(xs):\n    return xs[9]\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "start.geer"), []byte("print(deep.dig([1, 2]))\n"), 0o644)
	for l, want := range map[string]string{"en": "deep.geer, line 3: this list has 2 items", "tr": "deep.geer, satır 3: bu listede 2 eleman var"} {
		cmd := exec.Command(geer(t), "run", filepath.Join(dir, "start.geer"))
		cmd.Env = append(os.Environ(), "GEER_LANG="+l)
		if got, _ := cmd.CombinedOutput(); !strings.HasPrefix(string(got), want) {
			t.Errorf("%s", got)
		}
	}
}

// Encrypted connections must work with a trusted certificate and refuse any other.
func TestSecure(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("safe")) }))
	defer server.Close()
	dir := t.TempDir()
	port := server.URL[strings.LastIndex(server.URL, ":")+1:]
	src := "c = net.connect_secure(\"127.0.0.1\", " + port + ")\nc.send(\"GET / HTTP/1.0\\r\\n\\r\\n\")\nprint(text(c.read_all()).split(\"\\r\\n\")[-1])\n"
	file, trust := filepath.Join(dir, "tls.geer"), filepath.Join(dir, "cert.pem")
	os.WriteFile(file, []byte(src), 0o644)
	os.WriteFile(trust, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0o644)
	bin := geer(t)
	for _, c := range []struct{ cert, want string }{{trust, "safe\n"}, {os.DevNull, "Line 1: 127.0.0.1:" + port + " showed a certificate I can't trust"}} {
		if runtime.GOOS != "linux" {
			t.Skip("the test certificate is handed over in a way only Linux knows")
		}
		cmd := exec.Command(bin, "run", file)
		cmd.Env = append(os.Environ(), "GEER_LANG=en", "SSL_CERT_FILE="+c.cert, "SSL_CERT_DIR="+dir+"/none")
		if got, _ := cmd.CombinedOutput(); !strings.HasPrefix(string(got), c.want) {
			t.Errorf("wanted %q, got:\n%s", c.want, got)
		}
	}
}

// The example server has to survive good, wrong and rude visitors.
func TestServer(t *testing.T) {
	dir := t.TempDir()
	src, _ := os.ReadFile("examples/server.geer")
	os.WriteFile(filepath.Join(dir, "server.geer"), src, 0o644)
	build := exec.Command(geer(t), "build", "server.geer")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	cmd := exec.Command(filepath.Join(dir, "server"+exe(runtime.GOOS)), "0")
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	first, _ := bufio.NewReader(out).ReadString('\n')
	where := strings.TrimSpace(first[strings.Index(first, "http://"):])
	client := &http.Client{Transport: &http.Transport{}, Timeout: 5 * time.Second}
	for _, c := range []struct {
		path string
		code int
		has  string
	}{{"/", 200, "Hello from Geer"}, {"/time", 200, "clock"}, {"/nope", 404, "nothing at this address"}} {
		if c.path == "/time" {
			rude, err := net.Dial("tcp", strings.TrimPrefix(where, "http://"))
			if err != nil {
				t.Fatal(err)
			}
			rude.Write([]byte("\x00\xff\r\n\r\n"))
			rude.Close()
		}
		res, err := client.Get(where + c.path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != c.code || !strings.Contains(string(body), c.has) {
			t.Errorf("%s gave %d %s", c.path, res.StatusCode, body)
		}
	}
}

// One visitor's failure is reported and leaves the others alone.
func TestRudeVisitor(t *testing.T) {
	src := `
server = net.listen(0)
fn visit(client):
    name = client.read_line()
    if name == "rude": fail("rude visitor")
    client.send("hi {name}")
fn ask(name):
    c = net.connect("127.0.0.1", server.port())
    c.send(name + "\n")
    return text(c.read_all())
fn go(): server.serve(visit)
start(go)
print([ask("rude"), ask("ada")])
server.close()
`
	f := filepath.Join(t.TempDir(), "rude.geer")
	os.WriteFile(f, []byte(src), 0o644)
	cmd := exec.Command(geer(t), "run", f)
	cmd.Env = append(os.Environ(), "GEER_LANG=en")
	got, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(got), "Line 5: rude visitor") || !strings.Contains(string(got), `["", "hi ada"]`) {
		t.Errorf("%v %s", err, got)
	}
}

// serve starts a Geer program that listens on the port it is given, and waits until it answers.
func serve(t *testing.T, src string) string {
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	where := free.Addr().String()
	free.Close()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.geer"), []byte(src), 0o644)
	os.Mkdir(filepath.Join(dir, "public"), 0o755)
	os.WriteFile(filepath.Join(dir, "public", "a.css"), []byte("body{}"), 0o644)
	os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("secret"), 0o644)
	build := exec.Command(geer(t), "build", "app.geer")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	cmd := exec.Command(filepath.Join(dir, "app"+exe(runtime.GOOS)), where[strings.LastIndex(where, ":")+1:])
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	for i := 0; i < 100; i++ {
		if c, err := net.Dial("tcp", where); err == nil {
			c.Close()
			return "http://" + where
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the server never answered")
	return ""
}

func TestWebServer(t *testing.T) {
	where := serve(t, `
hits = {n: 0}
fn page(request):
    hits.n += 1
    path = request.path()
    if path == "/text": return web.reply(200, "<b>{request.query("q") or "-"}</b>")
    if path == "/html": return web.html("<b>{web.escape(request.query("q") or "")}</b>")
    if path == "/json": return web.json({n: int(request.json().n) + 1, method: request.method()})
    if path == "/form": return web.reply(200, request.form("a") or "nothing")
    if path == "/go": return web.redirect("/text")
    if path == "/slow":
        time.sleep(0.3)
        return web.reply(200, "slow")
    if path == "/fail": fail("on purpose")
    if path == "/head": return web.reply(200, request.header("X-Test") or "none")
    if path == "/hits": return web.json(hits.n)
    return web.file(file.join("public", path)) or web.reply(404, "missing")
web.serve(int(system.args()[0]), page)
`)
	client := &http.Client{Transport: &http.Transport{}, Timeout: 5 * time.Second}
	ask := func(method, path, body string) (int, string, http.Header) {
		req, _ := http.NewRequest(method, where+path, strings.NewReader(body))
		if method == "POST" {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		req.Header.Set("X-Test", "yes")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b), res.Header
	}
	for _, c := range []struct {
		method, path, body string
		code               int
		want, kind         string
	}{
		{"GET", "/text?q=%3Ci%3E", "", 200, "<b><i></b>", "text/plain"},
		{"GET", "/html?q=%3Ci%3E", "", 200, "<b>&lt;i&gt;</b>", "text/html"},
		{"POST", "/json", `{"n": 4}`, 200, `{"n": 5, "method": "POST"}`, "application/json"},
		{"POST", "/json", "junk", 500, "Something went wrong", "text/plain"},
		{"POST", "/form", "a=%C5%9Feker&b=2", 200, "şeker", "text/plain"},
		{"GET", "/go", "", 200, "<b>-</b>", "text/plain"},
		{"GET", "/fail", "", 500, "Something went wrong", "text/plain"},
		{"GET", "/head", "", 200, "yes", "text/plain"},
		{"GET", "/a.css", "", 200, "body{}", "text/css"},
		{"GET", "/../secret.txt", "", 404, "missing", "text/plain"},
		{"GET", "/%2e%2e/secret.txt", "", 404, "missing", "text/plain"},
		{"GET", "/..%2fsecret.txt", "", 404, "missing", "text/plain"},
		{"GET", "/..%5csecret.txt", "", 400, "Bad address\n", "text/plain"},
		{"GET", "/public", "", 404, "missing", "text/plain"},
	} {
		code, body, head := ask(c.method, c.path, c.body)
		if code != c.code || body != c.want || !strings.HasPrefix(head.Get("Content-Type"), c.kind) || head.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s %s gave %d %q %v", c.method, c.path, code, body, head)
		}
	}
	begin := time.Now()
	done := make(chan bool)
	for i := 0; i < 50; i++ {
		go func() { ask("GET", "/slow", ""); done <- true }()
	}
	for i := 0; i < 50; i++ {
		<-done
	}
	if took := time.Since(begin); took > 2*time.Second {
		t.Errorf("50 slow visitors took %v", took)
	}
}

// A handler may simply return a value.
func TestPlainAnswers(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`"hi"`, "200 hi"}, {`{a: 1}`, `200 {"a": 1}`}, {`none`, "404 Not found"}, {`[1, 2]`, "200 [1, 2]"}, {`bytes([65])`, "200 A"},
	} {
		where := serve(t, "web.serve(int(system.args()[0]), fn(request): "+c.src+")\n")
		res, err := http.Get(where)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if got := fmt.Sprint(res.StatusCode, " ", string(b)); got != c.want {
			t.Errorf("%s gave %q", c.src, got)
		}
	}
}

// The documents for people and agents must not fall behind the code.
func TestHandoff(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	agents, changes, guide := read("AGENTS.md"), read("CHANGELOG.md"), read("REHBER.md")
	if !strings.Contains(agents, "Version: "+version_name+".") {
		t.Errorf("AGENTS.md is not about version %s", version_name)
	}
	if _, rest, _ := strings.Cut(changes, "\n## "); !strings.HasPrefix(rest, version_name+" ") {
		t.Errorf("the first entry of CHANGELOG.md is not %s", version_name)
	}
	for word := range keywords {
		if !strings.Contains(agents, "`"+word+"`") {
			t.Errorf("AGENTS.md doesn't list the keyword %s", word)
		}
	}
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") && !strings.Contains(agents, "`"+f+"`") {
			t.Errorf("AGENTS.md doesn't mention %s", f)
		}
	}
	folders, _ := filepath.Glob("rt/*/*.go")
	for _, f := range folders {
		if name := filepath.ToSlash(filepath.Dir(f)); !strings.Contains(agents, "`"+name+"`") {
			t.Errorf("AGENTS.md doesn't mention %s", name)
		}
	}
	tests := read("geer_test.go") + read("fuzz_test.go")
	for _, part := range strings.Split(tests, "\nfunc Test")[1:] {
		if name := "Test" + part[:strings.Index(part, "(")]; !strings.Contains(agents, name) {
			t.Errorf("AGENTS.md doesn't mention %s", name)
		}
	}
	for name := range builtins {
		short := name[strings.Index(name, ".")+1:]
		if !strings.Contains(guide, "`"+short+"`") {
			t.Errorf("REHBER.md doesn't list %s", name)
		}
	}
}

// An editor asks with GEER_EDITOR and gets places like file.geer:3, also for text
// that isn't saved yet, and sees every print the moment it happens.
func TestEditor(t *testing.T) {
	bin, dir := geer(t), t.TempDir()
	env := append(os.Environ(), "GEER_LANG=en", "GEER_EDITOR=1")
	os.WriteFile(filepath.Join(dir, "tools.geer"), []byte("fn first(xs):\n    return xs[0]\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "sick.geer"), []byte("\nfn f()\n    return 1\n"), 0o644)
	name := filepath.Join(dir, "my notes.geer") // on disk it doesn't exist, and it has a space
	cases := []struct{ src, out, err string }{
		{"print(tools.first([1]))", "No problems found.\n", ""},
		{"x = 1\nprint(y)", "", "my notes.geer:2: I can't find \"y\"."},
		{"print(sick.f())", "", "sick.geer:2: this fn line needs"},
		{"fn a(x):\n    return x\n", "No problems found.\nmy notes.geer:1: a is never called", ""},
		{"", "No problems found.\n", ""},
	}
	for _, c := range cases {
		cmd := exec.Command(bin, "check", "--stdin", name)
		var out, trouble strings.Builder
		cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = env, strings.NewReader(c.src), &out, &trouble
		err := cmd.Run()
		if (err != nil) != (c.err != "") || !strings.HasPrefix(out.String(), c.out) || !strings.HasPrefix(trouble.String(), c.err) || c.err == "" && trouble.Len() > 0 {
			t.Errorf("%q gave %v\n%s\n%s", c.src, err, out.String(), trouble.String())
		}
	}

	os.WriteFile(name, []byte("print(\"ready\")\nx = input()\nprint(tools.first([1][5..6]))\n"), 0o644)
	cmd := exec.Command(bin, "run", name)
	cmd.Env = env
	in, _ := cmd.StdinPipe()
	pipe, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	screen := bufio.NewReader(pipe)
	if line, _ := screen.ReadString('\n'); line != "ready\n" {
		t.Errorf("the first line came as %q", line)
	}
	fmt.Fprintln(in, "go")
	rest, _ := io.ReadAll(screen) // the failure comes through the same pipe, after the output
	if cmd.Wait() == nil || !strings.HasPrefix(string(rest), "my notes.geer:3: ") {
		t.Errorf("a failure looked like this: %s", rest)
	}
}

// An editor may run a hidden copy. Problems then carry the name its user knows.
func TestShownName(t *testing.T) {
	bin, dir := geer(t), t.TempDir()
	hidden := filepath.Join(dir, "tmp_81.geer")
	for _, src := range []string{"x = 1\nprint(y)\n", "x = 1\nprint([1][x])\n"} {
		os.WriteFile(hidden, []byte(src), 0o644)
		cmd := exec.Command(bin, "run", hidden)
		cmd.Env = append(os.Environ(), "GEER_LANG=en", "GEER_EDITOR=new one.geer")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.HasPrefix(string(out), "new one.geer:2: ") {
			t.Errorf("%q gave %v\n%s", src, err, out)
		}
	}
}

// Without a wait or an input, a printed line has to reach an editor while the program still works.
func TestLivePrints(t *testing.T) {
	name := filepath.Join(t.TempDir(), "busy.geer")
	os.WriteFile(name, []byte("print(\"now\")\nn = 0\nfor:\n    n = (n + 1) % 1000\n"), 0o644)
	ready := filepath.Join(filepath.Dir(name), "ready"+exe(runtime.GOOS))
	cmd := exec.Command(geer(t), "build", name, "--out", ready)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	busy := exec.Command(ready)
	busy.Env = append(os.Environ(), "GEER_EDITOR=busy.geer")
	pipe, _ := busy.StdoutPipe()
	if err := busy.Start(); err != nil {
		t.Fatal(err)
	}
	line := make(chan string, 1)
	go func() { s, _ := bufio.NewReader(pipe).ReadString('\n'); line <- s }()
	select {
	case s := <-line:
		if s != "now\n" {
			t.Errorf("got %q", s)
		}
	case <-time.After(20 * time.Second):
		t.Error("the line never came")
	}
	busy.Process.Kill()
	busy.Wait()
}

// geer build puts the program where it is told to, and refuses half an option.
func TestBuildPlace(t *testing.T) {
	bin, dir := geer(t), t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.geer"), []byte("print(1 + 1)\n"), 0o644)
	out := filepath.Join(dir, "new name"+exe(runtime.GOOS))
	run := func(args ...string) (string, error) {
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		return string(b), err
	}
	if said, err := run("build", "a.geer", "--out", out); err != nil {
		t.Fatal(said)
	}
	if b, err := exec.Command(out).Output(); err != nil || string(b) != "2\n" {
		t.Errorf("the program gave %q, %v", b, err)
	}
	if said, err := run("build", "a.geer", "--out", "for_mac", "--for", "mac"); err != nil {
		t.Error(said)
	}
	for _, args := range [][]string{{"--out"}, {"--out", ""}, {"--for"}, {"--for", "amiga"}, {"--what", "x"}, {"--out", "a.geer"}} {
		if said, err := run(append([]string{"build", "a.geer"}, args...)...); err == nil {
			t.Errorf("%v was accepted: %s", args, said)
		}
	}
}

// The hint about range has to hold the user's own numbers, and the same rounds as in Python.
func TestRangeHint(t *testing.T) {
	defer func() { lang = "en" }()
	lang = "en"
	for src, want := range map[string]string{
		"range 1..99": "Write just 1..99.", "range (1..99)": "Write just 1..99.", "range(3)": "range(3) is written 0..2 here.",
		"range(2, 7)": "range(2, 7) is written 2..6 here.", "range(len(\"abc\"))": "two dots",
		"range(n)": "range(n) is written 0..n - 1 here.", "range(1, len(xs))": "is written 1..len(xs) - 1 here.",
	} {
		_, p := compile("n = 4\nxs = [1]\nfor i in " + src + ":\n    print(i)\n")
		if p == nil || p.line != 3 || !strings.Contains(p.text(), want) {
			t.Errorf("%s gave %v", src, p)
		}
	}
}

// The PATH of a stranger's computer must come out whole.
func TestPath(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `C:\Users\Ada\AppData\Local`)
	const mine = `C:\Users\Ada\AppData\Local\Programs\Geer\bin`
	long := strings.Repeat(`C:\some\long\folder;`, 400) + `D:\end`
	cases := []struct {
		path string
		add  bool
		want string
	}{
		{``, true, mine},
		{`C:\go\bin;%USERPROFILE%\x`, true, mine + `;C:\go\bin;%USERPROFILE%\x`},
		{mine + `;C:\a`, true, mine + `;C:\a`},
		{`C:\a;` + strings.ToUpper(mine) + `\;C:\b`, true, mine + `;C:\a;C:\b`},
		{`C:\a;%LOCALAPPDATA%\Programs\Geer\bin;C:\b`, false, `C:\a;C:\b`},
		{`C:\a;"` + mine + `"`, false, `C:\a`},
		{`C:\a;;C:\b;`, false, `C:\a;;C:\b;`},
		{mine, false, ``},
		{long, true, mine + ";" + long},
		{`C:\100%;C:\b`, true, mine + `;C:\100%;C:\b`},
	}
	for _, c := range cases {
		if got := edit_path(c.path, mine, c.add); got != c.want {
			t.Errorf("%q, %v gave\n%q", c.path, c.add, got)
		}
	}
}

// The first run says why it is slow, but only to a person and only once.
func TestFirstRun(t *testing.T) {
	bin, dir := geer(t), t.TempDir()
	name := filepath.Join(dir, "a.geer")
	os.WriteFile(name, []byte("print(1)\n"), 0o644)
	run := func(more ...string) string {
		cmd := exec.Command(bin, "run", name)
		cache, _ := exec.Command("go", "env", "GOCACHE").Output()
		cmd.Env = append(append(os.Environ(), "GEER_LANG=en", "XDG_CACHE_HOME="+dir, "HOME="+dir, "LOCALAPPDATA="+dir, "GOCACHE="+strings.TrimSpace(string(cache))), more...)
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	if out := run(); out != "1\n" {
		t.Errorf("without anybody watching: %q", out)
	}
	os.RemoveAll(filepath.Join(dir, "geer"))
	os.RemoveAll(filepath.Join(dir, "Library"))
	if out := run("GEER_EDITOR=1"); !strings.HasPrefix(out, "The first run gets") || !strings.HasSuffix(out, "\n1\n") {
		t.Errorf("the first time: %q", out)
	}
	if out := run("GEER_EDITOR=1"); out != "1\n" {
		t.Errorf("the second time: %q", out)
	}
}

func TestDoctor(t *testing.T) {
	cmd := exec.Command(geer(t), "doctor")
	cmd.Env = append(os.Environ(), "GEER_LANG=en")
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "a test program ran") {
		t.Errorf("%v\n%s", err, out)
	}
	cmd = exec.Command(geer(t), "doctor")
	cmd.Env = append(os.Environ(), "GEER_LANG=en", "PATH="+t.TempDir())
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "I can't find Go") {
		t.Errorf("without Go: %v\n%s", err, out)
	}
}

// Every way to ask the web, against a server that tells what it got.
func TestWebRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/slow":
			time.Sleep(300 * time.Millisecond)
		case "/move":
			http.Redirect(w, r, "/new", 302)
			return
		case "/no":
			w.WriteHeader(404)
		}
		w.Header().Set("X-Name", "ş")
		fmt.Fprintf(w, "%s %s %s %s %s", r.Method, r.URL.Path, r.Header.Get("X-Key"), body, r.Host)
	}))
	defer server.Close()
	src := `
at = "` + server.URL + `"
a = web.request("get", at + "/no")
print(a, a.status(), a.text().split(" ")[0..1], a.header("X-Nope") or "-")
b = web.request("PUT", at + "/a", {"X-Key": "k1", "Host": "geer.test"}, "data")
print(b.status(), b.text(), b.header("x-name"), b.headers()["X-Name"], b.bytes().len() > 5)
print(web.request("GET", at + "/move").address() == at + "/new")
print((web.request("GET", at + "/slow", {"a": "b"}, "", 0.05).status()) or error().ends_with("within 0.05 seconds."))
print(web.request("POST", at, {"a": "b"}, bytes([49]), 5).text().split(" ")[3])
`
	src = strings.Replace(src, "print((web.request(\"GET\", at + \"/slow\", {\"a\": \"b\"}, \"\", 0.05).status()) or error()", "slow = web.request(\"GET\", at + \"/slow\", {\"a\": \"b\"}, \"\", 0.05).text() or error()\nprint(slow", 1)
	want := "answer 404 404 [\"GET\", \"/no\"] -\n200 PUT /a k1 data geer.test ş ş true\ntrue\ntrue\n1\n"
	if got := run_text(t, src); got != want {
		t.Errorf("got:\n%s", got)
	}
}

// run_text runs a program and gives back everything it shows.
func run_text(t *testing.T, src string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "x.geer")
	os.WriteFile(f, []byte(src), 0o644)
	cmd := exec.Command(geer(t), "run", f)
	cmd.Dir = filepath.Dir(f)
	cmd.Env = append(os.Environ(), "GEER_LANG=en")
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// Archives come from strangers. Nothing may land outside the folder or replace a file.
func TestEvilZip(t *testing.T) {
	dir := t.TempDir()
	pack := func(name string, entries ...*zip.FileHeader) string {
		path := filepath.Join(dir, name)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		z := zip.NewWriter(f)
		for _, e := range entries {
			w, _ := z.CreateHeader(e)
			w.Write([]byte("x"))
		}
		z.Close()
		return filepath.ToSlash(path)
	}
	link := &zip.FileHeader{Name: "link"}
	link.SetMode(os.ModeSymlink | 0o777)
	good := &zip.FileHeader{Name: "good.txt"}
	out := filepath.Join(dir, "deep", "out")
	for i, evil := range []*zip.FileHeader{{Name: "../evil.txt"}, {Name: "/evil.txt"}, {Name: "a/../../evil.txt"}, {Name: `..\evil.txt`}, link} {
		path := pack(fmt.Sprintf("%d.zip", i), good, evil)
		got := run_text(t, fmt.Sprintf("zip.extract(%q, %q)", path, filepath.ToSlash(out)))
		if !strings.Contains(got, "wants to land outside the folder or is a link") {
			t.Errorf("%s: %s", evil.Name, got)
		}
		if _, err := os.Stat(out); err == nil {
			t.Fatalf("%s: something was unpacked", evil.Name)
		}
	}
	src := fmt.Sprintf("zip.extract(%q, %q)", pack("fine.zip", good), filepath.ToSlash(out))
	if got := run_text(t, src); got != "" {
		t.Error(got)
	}
	os.WriteFile(filepath.Join(out, "good.txt"), []byte("mine"), 0o644)
	if got := run_text(t, src); !strings.Contains(got, "already exists") {
		t.Error(got)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "good.txt")); string(b) != "mine" {
		t.Error("a file was replaced")
	}
}

// Go calls functions of the program from its own goroutines. They must take turns with the
// rest of the program, and a failure in one must not end the server.
func TestGoServer(t *testing.T) {
	got := run_text(t, `
hits = {n: 0}
fn count(w, r):
    n = hits.n
    time.sleep(0.001)
    hits.n += 1
    w.Header().Set("X-Hit", "{n}")
    w.Write("hi {r.URL.Query().Get("name")}")
go.http.HandleFunc("/", count)
go.http.HandleFunc("/bad", fn(w, r): fail("broken page"))
listener = go.net.Listen("tcp", "127.0.0.1:0")
at = "http://{listener.Addr()}"
fn serve(): go.http.Serve(listener, none) or print("closed")
start(serve)
names = (1..40).map(fn(i): "{at}/?name={i}")
print(names.together(fn(u): web.get(u)).unique().len(), hits.n)
print(web.status(at + "/bad"), web.get(at + "/?name=Ada"))
fired = {n: 0}
fn fire(): fired.n += 1
go.time.AfterFunc(go.time.Millisecond, fire)
time.sleep(0.1)
print(fired.n)
listener.Close()
`)
	if !strings.Contains(got, "Line 10: broken page") {
		t.Errorf("the failure of a visitor wasn't shown: %s", got)
	}
	if got = strings.Replace(got, "Line 10: broken page\n", "", 1); got != "40 40\n500 hi Ada\n1\nclosed\n" {
		t.Errorf("got:\n%s", got)
	}
}

// A program that writes to go.os.Stdout and reads go.os.Stdin itself still gets everything in order.
func TestGoStreams(t *testing.T) {
	f := filepath.Join(t.TempDir(), "x.geer")
	os.WriteFile(f, []byte(`print("a")
go.fmt.Println("b")
print(input())
go.fmt.Fprintln(go.os.Stdout, "c")
rest = go.bufio.NewScanner(go.os.Stdin)
for rest.Scan(): print("rest", rest.Text())
`), 0o644)
	cmd := exec.Command(geer(t), "run", f)
	cmd.Stdin = strings.NewReader("first\nsecond\nthird")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "a\nb\nfirst\nc\nrest second\nrest third\n" {
		t.Errorf("%v\n%s", err, out)
	}
}

// geer lib knows Geer's own modules, Go's packages and single names, and searches the rest.
func TestLib(t *testing.T) {
	for name, want := range map[string]string{
		"": "go.strings.Repeat", "text": "text.split(text, text) => list<text>", "strings": "go.strings.Repeat(s: text, count: int) => text",
		"go.time": "go.time.Date(", "time": "geer lib go.time", "http.Client": ".Do(req: http.Request) => http.Response", "os.File.Read": "os.File.Read(count: int) => bytes",
		"strings.Cut": "=> {before: text, after: text, found: bool}", "net/http": "go.http.Get", "rand": "go.crypto.rand", "json.Unmarshal": "Geer has none", "to_upper": "go.strings.ToUpper",
	} {
		args := []string{"lib"}
		if name != "" {
			args = append(args, name)
		}
		cmd := exec.Command(geer(t), args...)
		cmd.Env = append(os.Environ(), "GEER_LANG=en")
		if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), want) {
			t.Errorf("geer lib %s gave %v\n%.600s", name, err, out)
		}
	}
	for _, p := range golib().packages { // nothing in the list may trip it
		if text, found := lib_about("go." + strings.ReplaceAll(p.path, "/", ".")); !found || !strings.HasPrefix(text, "go.") {
			t.Errorf("%s: %.200s", p.path, text)
		}
		for name, i := range p.items {
			if text, found := lib_about("go." + i.home.short() + "." + name); !found || text == "" {
				t.Errorf("%s: %.200s", i.full(), text)
			}
		}
	}
	if text, found := lib_about("zzzzq"); found {
		t.Error(text)
	}
}
