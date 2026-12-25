// Pack makes the files people download to install Geer:
//
//	go run ./pack windows --ide path/to/multi-ide.exe
//	go run ./pack linux
//
// The result lies in dist/. It holds geer, a small Go that only knows what Geer needs,
// the lessons and the examples. Whoever installs it needs nothing else, not even a network.
//
// The Go inside is built from the source of the Go that runs this, so any system can
// pack for any other. The Windows installer also needs makensis (https://nsis.sourceforge.io).
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const arch = "amd64"

// builds_for lists every system that geer build --for can aim at.
var builds_for = []string{"windows", "linux", "darwin"}

// go_tools are the parts of Go that turn a pure Go program into an executable.
var go_tools = []string{"compile", "link", "asm"}

func main() {
	if err := pack(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "pack:", err)
		os.Exit(1)
	}
}

func pack(args []string) error {
	usage := errors.New("like this: go run ./pack windows [--ide multi-ide.exe]   or   go run ./pack linux")
	system, ide := "", ""
	switch {
	case len(args) == 1:
		system = args[0]
	case len(args) == 3 && args[1] == "--ide":
		system, ide = args[0], args[2]
	}
	if system != "windows" && system != "linux" {
		return usage
	}
	if _, err := os.Stat("rt"); err != nil {
		return errors.New("run this in Geer's own folder")
	}
	said, err := output(nil, "go", "run", ".", "version")
	if err != nil {
		return err
	}
	version := strings.TrimPrefix(strings.TrimSpace(said), "geer ")
	name := fmt.Sprintf("geer-%s-%s", version, system)
	home, err := filepath.Abs(filepath.Join("dist", name))
	if err != nil {
		return err
	}
	if err := os.RemoveAll(home); err != nil {
		return err
	}

	fmt.Println("geer", version, "for", system)
	if err := build(system, filepath.Join(home, "bin", "geer"+exe(system)), "."); err != nil {
		return err
	}
	if err := pack_go(system, filepath.Join(home, "engine")); err != nil {
		return err
	}
	if err := pack_reading(home); err != nil {
		return err
	}
	if ide != "" {
		if err := copy_file(ide, filepath.Join(home, "ide", filepath.Base(ide)), 0o755); err != nil {
			return err
		}
	}
	files, size, err := weigh(home)
	if err != nil {
		return err
	}
	fmt.Printf("%d files, %d MB\n", files, size>>20)
	if system == "linux" {
		return pack_linux(home, name)
	}
	return pack_windows(home, name, version)
}

// pack_go puts together a Go with three tools and only the packages Geer programs can use.
func pack_go(system, engine string) error {
	said, err := output(nil, "go", "env", "GOROOT")
	if err != nil {
		return err
	}
	root := strings.TrimSpace(said)
	if err := build(system, filepath.Join(engine, "bin", "go"+exe(system)), "cmd/go"); err != nil {
		return err
	}
	for _, tool := range go_tools {
		if err := build(system, filepath.Join(engine, "pkg", "tool", system+"_"+arch, tool+exe(system)), "cmd/"+tool); err != nil {
			return err
		}
	}
	files := []string{"VERSION", "go.env", "LICENSE", "PATENTS", "src/go.mod", "src/go.sum", "src/vendor/modules.txt"}
	include := filepath.Join(root, "pkg", "include")
	err = filepath.WalkDir(include, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		inside, err := filepath.Rel(root, path)
		files = append(files, filepath.ToSlash(inside))
		return err
	})
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for _, target := range builds_for {
		if err := list_sources(root, target, wanted); err != nil {
			return err
		}
	}
	for f := range wanted {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		if err := copy_file(filepath.Join(root, filepath.FromSlash(f)), filepath.Join(engine, filepath.FromSlash(f)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// offered reads golib.gz and gives the packages that programs can use with go.package.Name.
// They have to come from the same Go that gets packed.
func offered() ([]string, error) {
	file, err := os.Open("golib.gz")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	z, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	text, err := io.ReadAll(z)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(text), "\n")
	said, err := output(nil, "go", "env", "GOVERSION")
	if err != nil {
		return nil, err
	}
	if version := strings.TrimPrefix(strings.TrimSpace(said), "go"); lines[0] != version {
		return nil, fmt.Errorf("golib.gz is from Go %s, but this is Go %s. Run: go run ./bridge", lines[0], version)
	}
	var paths []string
	for _, line := range lines[1:] {
		if cols := strings.Split(line, "\t"); cols[0] == "P" {
			paths = append(paths, cols[1])
		}
	}
	return paths, nil
}

// list_sources adds the files of every standard package that Geer's engine needs on one system.
func list_sources(root, target string, wanted map[string]bool) error {
	paths, err := offered()
	if err != nil {
		return err
	}
	args := append([]string{"list", "-deps", "-json", "./rt/...", "math", "os"}, paths...)
	said, err := output([]string{"GOOS=" + target, "GOARCH=" + arch, "CGO_ENABLED=0"}, "go", args...)
	if err != nil {
		return err
	}
	for in := json.NewDecoder(strings.NewReader(said)); ; {
		var p struct {
			Dir, ImportPath                                          string
			Standard                                                 bool
			GoFiles, SFiles, HFiles, SysoFiles, EmbedFiles, CgoFiles []string
		}
		if err := in.Decode(&p); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		if !p.Standard {
			if !strings.HasPrefix(p.ImportPath, "geer/") {
				return fmt.Errorf("%s is from outside Go and Geer", p.ImportPath)
			}
			continue
		}
		dir, err := filepath.Rel(root, p.Dir)
		if err != nil {
			return err
		}
		for _, list := range [][]string{p.GoFiles, p.SFiles, p.HFiles, p.SysoFiles, p.EmbedFiles, p.CgoFiles} {
			for _, f := range list {
				wanted[filepath.ToSlash(filepath.Join(dir, f))] = true
			}
		}
		for _, f := range append(p.SFiles, p.HFiles...) {
			if err := add_headers(root, dir, f, wanted); err != nil {
				return err
			}
		}
	}
}

// add_headers follows the #include lines of an assembly file. Go's own list leaves out
// headers of other packages, like runtime's "cgo/abi_amd64.h".
func add_headers(root, dir, file string, wanted map[string]bool) error {
	b, err := os.ReadFile(filepath.Join(root, dir, file))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(b), "\n") {
		parts := strings.Split(line, `"`)
		if !strings.HasPrefix(line, "#include") || len(parts) != 3 || parts[1] == "go_asm.h" { // that one is made while compiling
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "pkg", "include", parts[1])); err == nil {
			continue // all of that folder comes along
		}
		header := filepath.Join(dir, filepath.FromSlash(parts[1]))
		if _, err := os.Stat(filepath.Join(root, header)); err != nil {
			if strings.HasSuffix(file, ".h") {
				continue // a header for a system or processor that isn't packed
			}
			return fmt.Errorf("%s wants %s, and I can't find it", filepath.Join(dir, file), parts[1])
		}
		wanted[filepath.ToSlash(header)] = true
	}
	return nil
}

// pack_reading adds what a person wants to read or try.
func pack_reading(home string) error {
	for from, to := range map[string]string{"docs/*.md": "docs", "REHBER.md": "docs", "CHANGELOG.md": "docs", "LICENSE": "docs", "examples/*.geer": "examples"} {
		found, err := filepath.Glob(filepath.FromSlash(from))
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return fmt.Errorf("nothing matches %s", from)
		}
		for _, f := range found {
			if err := copy_file(f, filepath.Join(home, to, filepath.Base(f)), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func pack_linux(home, name string) error {
	if err := copy_file(filepath.Join("pack", "install.sh"), filepath.Join(home, "install.sh"), 0o755); err != nil {
		return err
	}
	target := filepath.Join("dist", name+".tar.gz")
	if err := write_tar(target, home, name); err != nil {
		return err
	}
	return announce(target)
}

func pack_windows(home, name, version string) error {
	target, err := filepath.Abs(filepath.Join("dist", "geer-"+version+"-setup.exe"))
	if err != nil {
		return err
	}
	maker, err := find_makensis()
	if err != nil {
		return fmt.Errorf("%s is ready, but the installer needs NSIS: https://nsis.sourceforge.io", home)
	}
	lists := home + "-remove.nsh"
	if err := write_lists(home, lists); err != nil {
		return err
	}
	args := []string{"-V2", "-INPUTCHARSET", "UTF8", "-DVERSION=" + version, "-DFILES=" + home, "-DOUT=" + target, "-DLISTS=" + lists}
	if _, err := os.Stat(filepath.Join(home, "ide", "multi-ide.exe")); err == nil {
		args = append(args, "-DIDE")
	}
	if runtime.GOOS == "windows" { // there makensis wants its options with a slash
		for i, a := range args {
			if strings.HasPrefix(a, "-") {
				args[i] = "/" + a[1:]
			}
		}
	}
	said, err := output(nil, maker, append(args, filepath.Join("pack", "windows.nsi"))...)
	if err != nil {
		return err
	}
	fmt.Print(said)
	return announce(target)
}

// write_lists names every lesson and example, so that the uninstaller deletes those
// and leaves what the user put next to them.
func write_lists(home, target string) error {
	var b strings.Builder
	for _, folder := range []string{"docs", "examples"} {
		found, err := os.ReadDir(filepath.Join(home, folder))
		if err != nil {
			return err
		}
		for _, f := range found {
			fmt.Fprintf(&b, "Delete \"$INSTDIR\\%s\\%s\"\r\n", folder, f.Name())
		}
	}
	return os.WriteFile(target, []byte(b.String()), 0o644)
}

func find_makensis() (string, error) {
	if path, err := exec.LookPath("makensis"); err == nil {
		return path, nil
	}
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		path := filepath.Join(base, "NSIS", "makensis.exe")
		if _, err := os.Stat(path); base != "" && err == nil {
			return path, nil
		}
	}
	return "", exec.ErrNotFound
}

// build compiles one program for another system, without traces of this computer.
func build(system, out, what string) error {
	fmt.Println("building", what)
	_, err := output([]string{"GOOS=" + system, "GOARCH=" + arch, "CGO_ENABLED=0"}, "go", "build", "-trimpath", "-ldflags", "-s -w", "-o", out, what)
	return err
}

// output runs a program and gives back what it says. When it fails, the reason is in the error.
func output(env []string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = append(append(os.Environ(), "GOTOOLCHAIN=local", "GOFLAGS=", "GOWORK=off"), env...)
	var out, trouble bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &trouble
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s %s: %v\n%s%s", name, strings.Join(args, " "), err, out.String(), trouble.String())
	}
	return out.String(), nil
}

func copy_file(from, to string, mode fs.FileMode) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, b, mode)
}

// write_tar packs a folder. Rights are set by hand, because Windows doesn't know them.
func write_tar(target, home, name string) error {
	file, err := os.Create(target)
	if err != nil {
		return err
	}
	defer file.Close()
	zipped, err := gzip.NewWriterLevel(file, gzip.BestCompression)
	if err != nil {
		return err
	}
	out := tar.NewWriter(zipped)
	err = filepath.WalkDir(home, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		inside, err := filepath.Rel(home, path)
		if err != nil {
			return err
		}
		inside = filepath.ToSlash(inside)
		info, err := d.Info()
		if err != nil {
			return err
		}
		mode := int64(0o644)
		if strings.HasPrefix(inside, "bin/") || strings.HasPrefix(inside, "engine/bin/") || strings.HasPrefix(inside, "engine/pkg/tool/") || inside == "install.sh" {
			mode = 0o755
		}
		if err := out.WriteHeader(&tar.Header{Name: name + "/" + inside, Mode: mode, Size: info.Size(), ModTime: info.ModTime()}); err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = out.Write(b)
		return err
	})
	if err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := zipped.Close(); err != nil {
		return err
	}
	return file.Close()
}

func weigh(home string) (files int, size int64, err error) {
	err = filepath.WalkDir(home, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files++
		size += info.Size()
		return nil
	})
	return files, size, err
}

func announce(target string) error {
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	fmt.Printf("ready: %s (%.1f MB)\n", target, float64(info.Size())/(1<<20))
	return nil
}

func exe(system string) string {
	if system == "windows" {
		return ".exe"
	}
	return ""
}
