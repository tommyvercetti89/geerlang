// Geer: a small language that is pleasant to write by hand.
// It reads .geer files, checks them, writes Go code and lets the Go compiler do the rest.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const version_name = "0.5.0"

func main() {
	load_lang()
	editor = os.Getenv("GEER_EDITOR") != ""
	args := os.Args[1:]
	if len(args) == 0 {
		help()
		return
	}
	switch args[0] {
	case "run", "build", "check", "go":
		if len(args) < 2 {
			quit(say("Which file? Like this: geer ", "Hangi dosya? Şöyle yaz: geer ") + args[0] + " hello.geer")
		}
	}
	switch args[0] {
	case "run":
		os.Exit(run(args[1], args[2:]))
	case "build":
		build_command(args[1], args[2:])
	case "check":
		c := check_command(args[1:])
		fmt.Println(say("No problems found.", "Sorun yok."))
		for _, u := range c.units {
			for _, f := range u.prog.order {
				if !f.used {
					where := u.label()
					fmt.Printf(say("%v%v is never called, so I only checked its names.\n", "%v%v hiç çağrılmıyor, sadece isimlerine baktım.\n"), place(where, f.line, true), f.name)
				}
			}
		}
	case "go":
		fmt.Print(generate(load(args[1])))
	case "explain":
		explain()
	case "lib":
		lib_command(args[1:])
	case "doctor":
		os.Exit(doctor())
	case "path":
		path_command(args[1:])
	case "lang":
		lang_command(args[1:])
	case "version", "--version", "-v":
		fmt.Println("geer " + version_name)
	case "help", "--help", "-h":
		help()
	default:
		if strings.HasSuffix(args[0], ".geer") {
			os.Exit(run(args[0], args[1:]))
		}
		fmt.Fprintf(os.Stderr, say("There is no command %q.\n\n", "%q diye bir komut yok.\n\n"), args[0])
		help()
		os.Exit(2)
	}
}

func help() {
	fmt.Print(say(`Geer `+version_name+`

  geer run hello.geer          run a program
  geer build hello.geer        make one file that runs without Geer
  geer build hello.geer --for windows      (or linux, mac)
  geer build hello.geer --out bin/hello    choose the name and the folder
  geer check hello.geer        look for problems without running
  geer explain                 the longer story behind the last problem
  geer lang tr                 messages in Turkish (en for English)
  geer lib                     everything a program can use, also geer lib web
  geer go hello.geer           show the Go code Geer writes
  geer doctor                  check that everything Geer needs works
`, `Geer `+version_name+`

  geer run hello.geer          programı çalıştırır
  geer build hello.geer        Geer olmadan da çalışan tek dosya üretir
  geer build hello.geer --for windows      (ya da linux, mac)
  geer build hello.geer --out bin/hello    adını ve klasörünü sen seç
  geer check hello.geer        çalıştırmadan sorun arar
  geer explain                 son sorunu uzun uzun anlatır
  geer lang en                 mesajları İngilizce yapar (Türkçe için tr)
  geer lib                     kullanabileceğin her şey, geer lib web gibi
  geer go hello.geer           Geer'in yazdığı Go kodunu gösterir
  geer doctor                  Geer'in ihtiyaç duyduğu her şeyi dener
`))
}

func quit(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}

// settings_file gives a path in the user's settings folder, or "" if there is none.
func settings_file(name string) string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	dir := filepath.Join(base, "geer")
	if os.MkdirAll(dir, 0o755) != nil {
		return ""
	}
	return filepath.Join(dir, name)
}

func load_lang() {
	b, _ := os.ReadFile(settings_file("lang"))
	pick := strings.TrimSpace(string(b))
	if env := os.Getenv("GEER_LANG"); env != "" {
		pick = env
	}
	if pick == "tr" {
		lang = "tr"
	}
}

func lang_command(args []string) {
	if len(args) == 1 && (args[0] == "en" || args[0] == "tr") {
		lang = args[0]
		if err := os.WriteFile(settings_file("lang"), []byte(lang), 0o644); err != nil {
			quit(say("I couldn't save that: ", "Bunu kaydedemedim: ") + err.Error())
		}
		fmt.Println(say("Messages are in English now.", "Mesajlar artık Türkçe."))
		return
	}
	fmt.Println(say("Messages are in English. For Turkish: geer lang tr", "Mesajlar Türkçe. İngilizce için: geer lang en"))
}

func explain() {
	b, err := os.ReadFile(settings_file("last"))
	parts := strings.SplitN(string(b), "\n", 2)
	if err != nil || len(parts) < 2 {
		fmt.Println(say("There is no recent problem to explain.", "Anlatacak yeni bir sorun yok."))
		return
	}
	fmt.Println(parts[1])
	if s := story(parts[0]); s != "" {
		fmt.Println("\n" + s)
		return
	}
	fmt.Println("\n" + say("That's the whole story on this one.", "Bunun daha uzun bir hikâyesi yok."))
}

// load reads and checks a program. A problem in it ends geer with a message.
func load(path string) *checker {
	b, err := os.ReadFile(path)
	if err != nil {
		if _, e := os.Stat(path + ".geer"); e == nil {
			quit(fmt.Sprintf(say("I can't find %v. Did you mean %v.geer?", "%v yok. %v.geer mi demek istedin?"), path, path))
		}
		quit(fmt.Sprintf(say("I can't find the file %v.", "%v dosyasını bulamadım."), path))
	}
	main_file = shown_name(path)
	c, p := load_text(path, string(b))
	if p != nil {
		os.WriteFile(settings_file("last"), []byte(p.code+"\n"+p.text()), 0o644)
		quit(p.text())
	}
	return c
}

func load_text(path, src string) (*checker, *problem) {
	name := strings.TrimSuffix(filepath.Base(path), ".geer")
	return compile_all(name, src, neighbours(filepath.Dir(path)))
}

// check_command reads the program from its file, or with --stdin from an editor that
// hasn't saved it yet. The path still tells where the other files of the program are.
func check_command(args []string) *checker {
	if args[0] != "--stdin" {
		return load(args[0])
	}
	if len(args) != 2 {
		quit(say("Like this: geer check --stdin hello.geer", "Şöyle yaz: geer check --stdin hello.geer"))
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		quit(say("I couldn't read the program: ", "Programı okuyamadım: ") + err.Error())
	}
	main_file = shown_name(args[1])
	c, p := load_text(args[1], string(b))
	if p != nil {
		quit(p.text())
	}
	return c
}

// shown_name is what problems call the main file. An editor that runs a hidden copy of
// a file can put the name its user knows into GEER_EDITOR.
func shown_name(path string) string {
	if name := os.Getenv("GEER_EDITOR"); strings.HasSuffix(name, ".geer") {
		return name
	}
	return filepath.Base(path)
}

// neighbours reads .geer files from one folder. The name has to match exactly,
// also on systems that don't care about upper and lower case.
func neighbours(dir string) reader {
	return func(name string) (string, bool) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.Name() == name+".geer" && !e.IsDir() {
				b, err := os.ReadFile(filepath.Join(dir, e.Name()))
				return string(b), err == nil
			}
		}
		return "", false
	}
}

// compile handles a program that is a single file.
func compile(src string) (*checker, *problem) {
	return compile_all("main", src, func(string) (string, bool) { return "", false })
}

func compile_all(name, src string, read reader) (c *checker, p *problem) {
	defer func() {
		if r := recover(); r != nil {
			found, ok := r.(*problem)
			if !ok {
				panic(r)
			}
			p = found
		}
	}()
	return check(load_units(name, src, read)), nil
}
