package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Geer needs Go to finish a program. The installer brings a small one of its own:
//
//	<home>/bin/geer      this program
//	<home>/engine/       Go, with only the parts Geer uses
//
// Without that folder Geer takes the Go on the PATH.

// home_folder is where geer itself lives, also when it was started through a link.
func home_folder() string {
	self, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(self); err == nil {
		self = real
	}
	return filepath.Dir(self)
}

// own_go is the folder of the Go that came with Geer, or "" when there is none.
func own_go() string {
	bin := home_folder()
	if bin == "" {
		return ""
	}
	root := filepath.Join(filepath.Dir(bin), "engine")
	if info, err := os.Stat(filepath.Join(root, "bin", "go"+exe(runtime.GOOS))); err != nil || info.IsDir() {
		return ""
	}
	return root
}

// cache_folder holds the engine, finished programs and what Go keeps for next time.
func cache_folder() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "geer")
}

// go_command prepares a call to Go that never touches the network.
func go_command(dir string, args ...string) *exec.Cmd {
	name := "go"
	env := []string{"CGO_ENABLED=0", "GO111MODULE=on", "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off"}
	if root := own_go(); root != "" {
		// Settings of another Go on this computer must not reach this one.
		name = filepath.Join(root, "bin", "go"+exe(runtime.GOOS))
		env = append(env, "GOENV=off", "GOROOT="+root, "GOARCH="+runtime.GOARCH, "GOEXPERIMENT=", "GOCACHE="+filepath.Join(cache_folder(), "go-build"))
	}
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	return cmd
}

// check_age stops when a program uses something that the Go on this computer doesn't have
// yet. The Go that comes with Geer has everything in the list.
func check_age(c *checker) {
	if c.newest == nil || c.newest.since == 0 || own_go() != "" {
		return
	}
	out, err := go_command("", "env", "GOVERSION").Output()
	version := strings.TrimPrefix(strings.TrimSpace(string(out)), "go")
	if err != nil || go_minor(version) == 0 || go_minor(version) >= c.newest.since {
		return
	}
	quit(fmt.Sprintf(say("%v came with Go 1.%v, and the Go on this computer is %v.\nGeer's installer brings a newer one, or get it from https://go.dev/dl", "%v, Go 1.%v ile geldi, bu bilgisayardaki Go ise %v.\nGeer'in kurulum programı yenisini getirir, ya da https://go.dev/dl adresinden al."),
		c.newest.shown(), c.newest.since, version))
}

// go_minor is the 27 of 1.27.5, or 0 when it can't be read.
func go_minor(version string) int {
	parts := strings.Split(version, ".")
	if len(parts) < 2 || parts[0] != "1" {
		return 0
	}
	n := 0
	for _, r := range parts[1] {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func go_missing(err error) bool {
	return errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist)
}

// doctor checks every step from a program's text to a running program, and says what it finds.
// It also compiles the whole engine once, so the first real program starts quickly.
func doctor() int {
	good := func(en, tr string, args ...any) { fmt.Printf("  ok  "+say(en, tr)+"\n", args...) }
	note := func(en, tr string, args ...any) { fmt.Printf("  !   "+say(en, tr)+"\n", args...) }
	bad := func(en, tr string, args ...any) int {
		fmt.Printf("  X   "+say(en, tr)+"\n", args...)
		return 1
	}
	fmt.Println("Geer " + version_name)

	out, err := go_command("", "env", "GOVERSION").CombinedOutput()
	version := strings.TrimPrefix(strings.TrimSpace(string(out)), "go")
	if go_missing(err) {
		return bad("I can't find Go. Install Geer again, or get Go from https://go.dev/dl",
			"Go'yu bulamadım. Geer'i yeniden kur ya da https://go.dev/dl adresinden Go'yu al.")
	}
	if err != nil {
		return bad("Go is here but doesn't start: %v", "Go burada ama çalışmıyor: %v", strings.TrimSpace(string(out)))
	}
	if root := own_go(); root != "" {
		good("Go %v, the one that came with Geer", "Go %v, Geer ile birlikte gelen", version)
	} else {
		good("Go %v, installed on this computer", "Go %v, bilgisayarda kurulu olan", version)
	}

	dir := workshop()
	good("work folder: %v", "çalışma klasörü: %v", dir)

	started := time.Now()
	if out, err := go_command(dir, "build", "-trimpath", "./rt/...").CombinedOutput(); err != nil {
		return bad("the engine didn't compile: %v", "motor derlenmedi: %v", strings.TrimSpace(string(out)))
	}
	must_do(os.MkdirAll(filepath.Join(dir, "bin"), 0o755)) // run sees this and skips its note about the first time
	good("the engine is ready (%.1f seconds)", "motor hazır (%.1f saniye)", time.Since(started).Seconds())

	started = time.Now()
	c, p := compile(`print("geer".upper(), 6 * 7)`)
	if p != nil {
		return bad("the test program has a problem: %v", "deneme programında sorun var: %v", p.text())
	}
	test := filepath.Join(dir, fmt.Sprintf("doctor.%d%s", os.Getpid(), exe(runtime.GOOS)))
	defer os.Remove(test)
	go_build(dir, generate(c), test, "", "")
	answer, err := exec.Command(test).CombinedOutput()
	if err != nil || strings.TrimSpace(string(answer)) != "GEER 42" {
		return bad("the test program didn't run: %v %v\nA virus scanner may have stopped it.",
			"deneme programı çalışmadı: %v %v\nBir virüs tarayıcı durdurmuş olabilir.", err, strings.TrimSpace(string(answer)))
	}
	good("a test program ran (%.1f seconds)", "deneme programı çalıştı (%.1f saniye)", time.Since(started).Seconds())

	found, err := exec.LookPath("geer")
	mine := filepath.Join(home_folder(), "geer"+exe(runtime.GOOS))
	switch {
	case err != nil:
		note("a terminal can't find geer by its name yet.\n      Open a new terminal, or add this folder to your PATH: %v",
			"terminal geer komutunu henüz tanımıyor.\n      Yeni bir terminal aç ya da şu klasörü PATH'e ekle: %v", home_folder())
	case !same_file(found, mine):
		note("typing geer starts another copy: %v\n      This one is %v", "geer yazınca başka bir kopya açılıyor: %v\n      Bu ise şurada: %v", found, mine)
	default:
		good("a terminal finds geer", "terminal geer komutunu tanıyor")
	}
	return 0
}

func same_file(a, b string) bool {
	one, err := os.Stat(a)
	two, err2 := os.Stat(b)
	return err == nil && err2 == nil && os.SameFile(one, two)
}

// path_command puts geer's folder on the PATH, or takes it off. The installer uses it.
func path_command(args []string) {
	if len(args) != 1 || args[0] != "add" && args[0] != "remove" {
		quit(say("Like this: geer path add", "Şöyle yaz: geer path add"))
	}
	if err := change_path(home_folder(), args[0] == "add"); err != nil {
		quit(say("I couldn't change the PATH: ", "PATH'i değiştiremedim: ") + err.Error())
	}
	fmt.Println(say("Done. New terminals will notice.", "Tamam. Yeni açılan terminaller bunu görür."))
}
