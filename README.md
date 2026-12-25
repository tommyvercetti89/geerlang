<img src="logo.svg" width="140" alt="Geer">

# Geer

A small language that is pleasant to write by hand. Eleven keywords, readable error messages, and programs that become a single fast executable.

```geer
fn greet(name):
    return "Hello {name}"

for name in ["Ada", "Alan", "Grace"]:
    print(greet(name))
```

## Install

**Windows 10 or newer:** run `geer-0.5.0-setup.exe`. It needs no admin rights, no network and no other program.

**Linux:** unpack `geer-0.5.0-linux.tar.gz` and run `sh install.sh` inside. `sh install.sh --remove` takes Geer away again.

The installers are not part of this repository. `go run ./pack windows` and `go run ./pack linux` make them, section 13 of [AGENTS.md](AGENTS.md) says how.

**From source,** with [Go](https://go.dev/dl) 1.21 or newer:

```
git clone https://github.com/tommyvercetti89/geerlang
cd geerlang
go install .
```

Then, in a new terminal:

```
geer run examples/guess.geer
```

If something doesn't work, `geer doctor` says what is missing. After an install from source, the terminal finds `geer` when Go's `bin` folder is on your PATH. `go env GOPATH` shows where it is.

The first run takes several seconds, because Geer's engine is compiled once. Unchanged programs start at once after that. The installers do this step for you.

Learn the language in fifteen short lessons: [English](docs/learn.md), [Türkçe](docs/ogren.md).

## Commands

| Command | What it does |
| --- | --- |
| `geer run a.geer` | runs a program |
| `geer build a.geer` | makes one file that runs without Geer or Go |
| `geer build a.geer --for windows` | the same for windows, linux or mac |
| `geer build a.geer --out bin/a` | with a name and a folder of your choice |
| `geer check a.geer` | looks for problems without running |
| `geer lib`, `geer lib web` | everything a program can use, offline |
| `geer explain` | the longer story behind the last problem |
| `geer lang tr` | messages in Turkish, `en` for English |
| `geer go a.geer` | shows the Go code Geer writes |
| `geer doctor` | checks that everything Geer needs works |

## The eleven keywords

`fn` `return` `if` `else` `for` `in` `break` `continue` `and` `or` `not`

`true`, `false` and `none` are ready-made values.

## The library

Geer has modules for files, the web, JSON, CSV, archives, encryption, statistics, sockets and more. No imports.

For everything else there is Go's own library. Write what Go code says, with `go.` in front:

```geer
print(go.strings.Repeat("ab", 3))
n = go.strconv.Atoi("12x") or 0
print(5 * go.time.Second, n)
```

These calls compile to plain Go calls, so they run at Go's speed. `geer lib strings` shows what a package offers.

## What you can build

| Example | What it shows |
| --- | --- |
| `examples/notes.geer` | a website where visitors leave notes |
| `examples/server.geer` | a web server on plain sockets |
| `examples/ports.geer`, `examples/banner.geer` | network tools for your own devices |
| `examples/certificate.geer` | shows the certificate of a website, with Go's library |
| `examples/tidy.geer` | automation: sorts a folder by file type |
| `examples/report.geer` | reads JSON from the web, writes a report |
| `examples/brainfuck.geer` | an interpreter for another language |

A program can have several files. `helpers.clean(x)` finds `helpers.geer` in the same folder, without an import.

## How it works

1. `units.go` collects the files of the program.
1. `lexer.go` splits the text into words.
1. `parser.go` builds a tree from them.
1. `infer.go` finds the type of every value. You never write one.
1. `golib.go`, `gocalls.go` and `gocode.go` connect programs with Go's library.
1. `codegen.go` writes Go code, and the Go compiler makes the program.

`rt/` is the engine that every finished program carries. `pack/` makes the installers. `messages.go` holds every message in both languages.

## Tests

```
go test .
```

The tests run whole programs, check around two hundred mistakes for the right line and message, and damage working programs at random to see if the compiler ever breaks.

## For contributors and AI agents

Start with [AGENTS.md](AGENTS.md). It explains the design, the rules and how to add things. [CHANGELOG.md](CHANGELOG.md) holds the history.

## Editor

Multi IDE colors Geer, runs it with F5, marks mistakes while you type and builds for other systems. The Windows installer can bring it along.

## Not there yet

Geer is version 0.5. Tasks take turns, so waiting happens side by side but calculations don't. It has no classes, no packages from other people and no graphics. Go's library comes along, except for channels and pointers to plain values.

## License

Geer is under the [BSD 3-Clause License](LICENSE), the same kind that Go uses.

`golib.gz` lists the names in Go's standard library with the first sentence of their documentation. Those texts are copyright of The Go Authors, under the license in [third_party/go/LICENSE](third_party/go/LICENSE).
