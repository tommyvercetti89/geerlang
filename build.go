package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed rt
var engine embed.FS

func short_hash(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		fmt.Fprintf(h, "%d:%s", len(p), p)
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// workshop is the folder where Geer keeps its engine and finished programs.
func workshop() string {
	var all []string
	fs.WalkDir(engine, "rt", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := engine.ReadFile(path)
			all = append(all, path, string(b))
		}
		return nil
	})
	dir := filepath.Join(cache_folder(), short_hash(all...))
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		return dir
	}
	for i := 0; i < len(all); i += 2 {
		path := filepath.Join(dir, filepath.FromSlash(all[i]))
		must_do(os.MkdirAll(filepath.Dir(path), 0o755))
		must_do(os.WriteFile(path, []byte(all[i+1]), 0o644))
	}
	must_do(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module geer\n\ngo 1.21\n"), 0o644))
	return dir
}

func must_do(err error) {
	if err != nil {
		quit(say("I couldn't prepare my work folder: ", "Çalışma klasörümü hazırlayamadım: ") + err.Error())
	}
}

// go_build compiles the generated code into the file out.
func go_build(dir, code, out, system string, flags string) {
	app := filepath.Join(dir, "app", short_hash(code))
	must_do(os.MkdirAll(app, 0o755))
	defer os.RemoveAll(app)
	must_do(os.WriteFile(filepath.Join(app, "main.go"), []byte(code), 0o644))
	cmd := go_command(dir, "build", "-trimpath", "-ldflags", "-s -w "+flags, "-o", out, "./app/"+filepath.Base(app))
	if system != "" {
		cmd.Env = append(cmd.Env, "GOOS="+system)
	}
	var trouble bytes.Buffer
	cmd.Stdout, cmd.Stderr = &trouble, &trouble
	err := cmd.Run()
	if err == nil {
		return
	}
	if go_missing(err) {
		quit(say("Geer needs Go to build programs, and I can't find it.\nGeer's installer brings its own. Or get Go from https://go.dev/dl and open a new terminal.", "Geer programları derlemek için Go kullanıyor ama bulamadım.\nGeer'in kurulum programı Go'yu yanında getirir. Ya da https://go.dev/dl adresinden kur, sonra yeni bir terminal aç."))
	}
	report := settings_file("trouble.txt")
	os.WriteFile(report, []byte(trouble.String()+"\n"+code), 0o644)
	quit(fmt.Sprintf(say("This one is Geer's fault, not yours: your program is fine, but I couldn't turn it into Go.\nThe details are in %v", "Bu hata senin değil, Geer'in: programında sorun yok ama Go'ya çeviremedim.\nAyrıntılar şurada: %v"), report))
}

func run(path string, args []string) int {
	c := load(path)
	code := generate(c)
	dir := workshop()
	bin := filepath.Join(dir, "bin", short_hash(code)+exe(runtime.GOOS))
	if _, err := os.Stat(bin); err != nil {
		if _, err := os.Stat(filepath.Dir(bin)); err != nil && watched() {
			fmt.Fprintln(os.Stderr, say("The first run gets Geer's engine ready. That takes a moment, but only once.", "İlk çalıştırmada Geer'in motoru hazırlanıyor. Biraz sürer ama bir kez olur."))
		}
		must_do(os.MkdirAll(filepath.Dir(bin), 0o755))
		sweep(filepath.Dir(bin))
		check_age(c)
		fresh := fmt.Sprintf("%s.%d%s", bin, os.Getpid(), exe(runtime.GOOS))
		go_build(dir, code, fresh, "", "")
		if os.Rename(fresh, bin) != nil {
			bin = fresh
		}
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), "GEER_LANG="+lang, "GEER_LAST="+settings_file("last"))
	if editor {
		cmd.Env = append(cmd.Env, "GEER_EDITOR="+main_file)
	}
	signal.Notify(make(chan os.Signal, 1), os.Interrupt) // Ctrl+C belongs to the program
	err := cmd.Run()
	var stopped *exec.ExitError
	if errors.As(err, &stopped) {
		if code := stopped.ExitCode(); code >= 0 {
			return code
		}
		return 1
	}
	if err != nil {
		quit(say("I couldn't start the program: ", "Programı başlatamadım: ") + err.Error())
	}
	return 0
}

// watched is true when a person sees what geer writes about its own work.
func watched() bool {
	info, err := os.Stderr.Stat()
	return editor || err == nil && info.Mode()&os.ModeCharDevice != 0
}

// sweep drops finished programs that were built more than a week ago.
func sweep(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 7*24*time.Hour {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

func exe(system string) string {
	if system == "windows" {
		return ".exe"
	}
	return ""
}

func build_command(path string, args []string) {
	system, name := runtime.GOOS, ""
	for len(args) > 0 {
		if len(args) == 1 || args[1] == "" || args[0] != "--for" && args[0] != "--out" {
			quit(say("Like this: geer build hello.geer --for windows --out folder/hello.exe", "Şöyle yaz: geer build hello.geer --for windows --out klasor/hello.exe"))
		}
		if args[0] == "--out" {
			name = args[1]
		} else {
			known := map[string]string{"windows": "windows", "linux": "linux", "mac": "darwin"}
			if system = known[args[1]]; system == "" {
				quit(say("I can build for windows, linux or mac.", "windows, linux ya da mac için derleyebilirim."))
			}
		}
		args = args[2:]
	}
	c := load(path)
	check_age(c)
	code := generate(c)
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), ".geer") + exe(system)
	}
	out, err := filepath.Abs(name)
	must_do(err)
	if same, _ := filepath.Abs(path); same == out {
		quit(say("Give the file a name that ends with .geer first.", "Önce dosyanın adını .geer ile bitir."))
	}
	target := system
	if system == runtime.GOOS {
		target = ""
	}
	go_build(workshop(), code, out, target, "-X geer/rt.Lang="+lang)
	fmt.Println(say("Done: ", "Hazır: ") + name)
}
