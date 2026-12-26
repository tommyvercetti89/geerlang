# Geer: handoff for AI agents and new contributors

Version: 0.5.0. Read this file before you change anything. `CHANGELOG.md` holds the history.

**After every addition, removal or fix, update this file and `CHANGELOG.md` in the same change.** `TestHandoff` fails when they fall behind.

## 1. What Geer is

A general-purpose language that is meant to be pleasant to write by hand. It compiles `.geer` files to Go, and the Go compiler makes one executable.

Order of priorities when two goals collide:

1. Never give a silently wrong result.
2. Easy to read and write for someone who knows a little Python.
3. Small: few keywords, one obvious way.
4. Fast.

Talk to the owner in Turkish. Code, comments and this file are in English.

## 2. Try it

```
go install .                          # needs Go 1.21 or newer, no other dependencies
geer run examples/guess.geer
geer go examples/guess.geer           # shows the generated Go, the best debugging tool
go test ./...                         # everything
GEER_FUZZ=20000 go test -run Broken . # longer random damage test
```

`geer` itself needs Go at run time: the one its installer brought (section 13), or `go` on the PATH. Finished programs don't.

`geer doctor` checks the whole way from a program's text to a running program. Start there when something doesn't work on somebody's computer.

## 3. The language in one minute

Keywords (11, the owner allows up to 15 but wants none added without need):
`and` `break` `continue` `else` `fn` `for` `if` `in` `not` `or` `return`

`true`, `false` and `none` are values, not keywords.

```geer
fn find(people, name, fallback = none):
    for p in people:
        if p.name == name:
            return p
    return fallback

people = [{name: "Ada", age: 36}]
print(find(people, "Ada").age, find(people, "Bob") == none)
print(people.sort(fn(p): p.age).map(fn(p): p.name))
age = int(input("Age: ")) or 0
```

- Types are inferred, never written. A name keeps one type.
- `f(x, y)` and `x.f(y)` are the same call. A record can also hold a named function: `r.f(y)` calls that field without passing the record, unless a function named `f` is declared in the file.
- `a..b` includes both ends. Indexes start at 0, `-1` is the last.
- `{name: 1}` is a record with fixed fields, `{"name": 1}` is a map.
- `or` between true/false values is logic. After anything else it catches a failure or none.
- A line that starts with `.name` continues the line above, so long chains can be split.
- No imports: `file.read(...)` is a built-in module, `helpers.f(...)` is `helpers.geer` in the same folder, `go.strings.Repeat(...)` is Go's own library (section 15).
- Full reference in Turkish: `REHBER.md`. Lessons: `docs/learn.md`, `docs/ogren.md`.

## 4. How a program becomes an executable

| Step | File | Result |
| --- | --- | --- |
| collect files | `units.go` | `[]*unit`, a file after the files it uses |
| words | `lexer.go` | tokens, with indent and dedent |
| tree | `parser.go`, `ast.go` | one `program` per file |
| types and checks | `infer.go`, `types.go`, `builtins.go` | `checker` with one `version` per function and input types |
| Go code | `codegen.go` | one `main.go` as text |
| executable | `build.go` | `go build` in the user's cache folder, with `rt/` next to it |

`golib.go`, `gocalls.go` and `gocode.go` are the way into Go's library, section 15. `library.go` is `geer lib`.

`toolchain.go` finds Go and calls it without a network, and holds `geer doctor`. `path.go`, `path_windows.go` and `path_other.go` are `geer path add` and `remove`, which the Windows installer uses. `icon_windows_amd64.syso` gives `geer.exe` its icon; Go links it in by its name.

`main.go` is the command line. `messages.go` holds every compile-time message in both languages, plus the longer stories for `geer explain`.

`rt/` is the engine that ships inside every finished program, embedded into `geer` with `go:embed`:

| Package | Holds |
| --- | --- |
| `rt` | numbers, text, lists, maps, records, bytes, files, dates, JSON values, `Maybe`, failures (`errors.go`), tasks (`tasks.go`), what `go.` needs (`bridge.go`) |
| `rt/crypto` `rt/json` `rt/regex` `rt/system` `rt/csv` `rt/zip` `rt/url` `rt/stats` `rt/color` | the modules of the same name |
| `rt/net` | ports, TCP, UDP |
| `rt/secure` | TLS client, apart because it is big |
| `rt/web` | HTTP client (`web.go`, `request.go`) and server (`serve.go`) |

Only packages a program uses are linked in, so small programs stay small.

## 5. Things you must know before touching the compiler

**Versions.** A function is type-checked when it is called, once per set of input types (`call_function`). Each `version` has its own maps from expressions to types, because the tree is shared. Functions that are never called only get their names checked.

**Restarts.** Inference walks the program in running order. When something turns out to be wider than thought, it sets a flag and panics with `restart{}`, and `round()` begins again. Flags: `widen` (whole number became decimal) and `hollow` (can be none). They exist for names, function results (key `=`) and record fields (`stretch_field`). A restart must always set a new flag, or it loops.

**`fits` and `wants`.** `fits(node, have, want)` checks a value against its destination and stores the destination in `wants[node]`. Codegen converts from `types[node]` to `wants[node]` in `convert`. That is the only place for conversions: int to float, value to `Maybe`, `Maybe` to value (with a run-time check), value to JSON data. A new context that needs a definite value calls `solid`, not `value`.

**Unknown types.** A `k_var` is linked to its type later. It can already have fields, when `x.name` was read first. Records can contain themselves, so every walk over types needs a `seen` guard or must stop at records. `unify` merges two record types into one node.

**Trying out.** `attempt(f)` undoes all type changes when `f` returns false. Any new mutation inside `unify` has to be recorded in `trail`.

**Definite values.** `flow` tracks which names surely have a value. Names from a `for` line are new for every loop and end with it, unless they had a value before.

**`or`.** `catches[node]` says which of five forms to generate: `logic`, `maybe`, `do`, `value`, `chain`. A failing call on the left of a true/false `or` is not caught on purpose: it would hide bugs in conditions.

**Lines.** Generated Go carries `//line x.geer:n`. The main file is called `.geer` there. The engine finds the line of a failure by looking for the nearest `.geer` frame on the stack (`find_line`).

**Go names.** Everything from the user gets a prefix (`v3_`, `g0_1_`, `f2_`, `l0_1_`, `F_`), so no Geer name can collide with Go.

## 6. Tasks: the concurrency model

One lock (`world`) is held by the task that runs. It is released only inside `rt.Wait(func)`, which wraps every blocking operation. Result: no data races and no locks in the language, but calculations don't run in parallel.

Rules for engine code:

- Anything that can block goes into `rt.Wait`, and that function must not touch Geer values, print, or read `Depth`.
- Copy what you need from lists and maps before `rt.Wait`.
- New goroutines run Geer code only through `rt.RunTask`.
- Globals of the engine that survive a wait have to be saved in `Wait`, like `Depth` and `last_failure`.

`start(fn(): ...)` copies the outer names when it starts, so loops behave as people expect.

## 7. Recipes

**Before you add a built-in**: look at `geer lib`. What Go's library already does well needs no second home. A module of Geer's own is for things people do every day, where a shorter or safer form is worth it.

**Add a built-in function**: one line in `builtin_table` (`builtins.go`): `name | inputs => result | Go code`. `!` after the name means the result may be ignored. `a`, `b`, `k`, `o` are type letters (`o` can be ordered, `k` can be a map key, `z` never returns). Write the Go function in `rt/`, add a test in `tests/`, list it in `REHBER.md`. A new module also goes into the list of packages in `init` there. Multi IDE colors built-ins by name: add it to `is_builtin` or `is_member` in its `src/syntax/geer.rs` too.

**Words from other languages**: `foreign` and `needless` in `parser.go`, `unknown_or` in `infer.go`. When the user's line can be put right, show the corrected piece with their own names and numbers, like `explain_range` does for `range`.

**Add a message**: compile time in `messages.go`, run time in `rt/errors.go`. Always both languages. At most three lines.

**Add a type**: `types.go` (kind, `describe`), `read_type` and `method_home` in `builtins.go`, `go_type` in `codegen.go`. Values that are handles implement `GeerText() string`.

**Add syntax**: `lexer.go`, `ast.go`, `parser.go`, `infer_new` or `statement` in `infer.go`, `walk` in `infer.go`, `plain` or `statement` in `codegen.go`. Then add pieces of it to `fuzz_test.go`.

**Talk to an editor**: section 14.

## 8. Style

- Go code uses snake_case for everything unexported, by the owner's choice. Run `gofmt`.
- No dependencies outside Go's standard library. `go.mod` stays at 1.21.
- Messages sound like a friend who knows the language and looks at the same screen: short, about the user's own code, with a way out. No praise, no jokes, no exclamation marks, no blame. Turkish is written fresh, not translated word by word.
- Never search the text of a system error. It comes in the language of the system. Use `errors.Is` and numbers.
- When something can't be known for sure, ask ("Is that the one?") instead of claiming.
- This repository is public. No real names, addresses, keys or paths of somebody's computer in code, documents or examples. Example people are Ada, Alan and Grace.
- `.gitattributes` keeps line endings at LF everywhere. `pack/install.sh` would not run on Linux with others.

## 9. Tests

| Test | Checks |
| --- | --- |
| `TestPrograms` | `tests/*.geer` and `tests/files/main.geer` print exactly what the `.out` file holds |
| `TestMistakes` | wrong programs give the right message on the right line |
| `TestMessages` | every message formats well in both languages |
| `TestFailures` | run-time failures name the right line |
| `TestFiles` | problems name the right file |
| `TestSecure`, `TestServer`, `TestWebServer`, `TestPlainAnswers`, `TestRudeVisitor` | network features with real connections |
| `TestEditor`, `TestLivePrints` | what Multi IDE relies on: `check --stdin`, places like `a.geer:3: `, prints that show at once |
| `TestShownName` | an editor's hidden copy of a file is called by the name its user knows |
| `TestRangeHint` | the answer to Python's `range` holds the user's own numbers and gives the same rounds |
| `TestGoLibrary` | writes a program for everything `go.` offers and compiles it for all three systems. Takes a minute, `go test -short` skips it, `KEEP=folder` keeps the code |
| `TestGoServer`, `TestGoStreams` | Go calling functions of a program from other goroutines, and sharing the screen and the keyboard |
| `TestLib` | `geer lib`, for every package and name in the list |
| `TestWebRequest`, `TestEvilZip` | `web.request`, and archives that want to escape |
| `TestBuildPlace` | `geer build` with `--out` and `--for` |
| `TestPath` | editing a Windows PATH leaves everybody else's folders alone |
| `TestDoctor`, `TestFirstRun` | `geer doctor` with and without Go, and the note about the slow first run |
| `TestDocuments` | every ```` ```geer ```` block in the documents compiles |
| `TestMain` | builds the compiler once and cleans up |
| `TestBroken` | randomly damaged programs give a message or valid Go, never a crash |
| `TestHandoff` | this file, the changelog and `REHBER.md` are up to date |
| `TestWindowsErrors` in `rt/net` | Windows error numbers, on any system |
| `rt/crypto` | PBKDF2 against published values |

The installers have no automatic test. After a change in `pack/`: install, `geer doctor`, run and build an example, install again over it, uninstall, and look at what is left. `unshare -rn` with an empty PATH shows on Linux that nothing outside is needed. The Windows one runs under Wine.

After a deliberate change of output: `geer run tests/x.geer > tests/x.out`, and read the difference before you keep it.

`GEER_LANG=en` or `tr` overrides the language setting. When Go refuses the generated code, the user sees "This one is Geer's fault" and the details are in `trouble.txt` in the settings folder.

## 10. Decisions and their reasons

| Decision | Reason |
| --- | --- |
| Compile to Go instead of an own backend | speed, garbage collection and a rich library for free |
| Whole numbers stop on overflow | a wrong number is worse than a stopped program |
| `print(3.0)` shows `3` | beginners read `number("3")` back as they typed it |
| `sort` and friends return a new list | the compiler complains when the result is dropped, so Python habits don't fail silently |
| Functions can't change outer names | hidden changes are hard to follow; shared lists and records cover the need |
| `net.listen(p)` and `web.serve(p, f)` listen on this computer only | opening to the network has to be a choice: `"0.0.0.0"` |
| Text answers of `web.serve` are plain text | user input can't become HTML by accident; pages need `web.html` |
| `file.delete` refuses folders with content, `file.move` and `file.copy` never overwrite | a typo should not destroy data |
| End of input is not caught by `or` | "ask again" loops would never end |
| Nameless `fn` only as an argument of a built-in | keeps function values simple: each one is known at compile time |
| Patterns use Go's engine | no pattern can hang on hostile input |
| The installer brings a trimmed Go instead of asking for one | installing has to be one step, also offline. The Go of the user stays untouched, because `engine/` is never on the PATH |
| Installs per user, without admin rights | nothing here needs more, and a school or work computer allows it |
| `geer path add` edits the registry itself | `setx` cuts a PATH at 1024 characters, and NSIS reads no more than that either |
| Bare `geer build` flags are pairs: `--for x`, `--out y` | one rule, easy to check |
| `go.` in front of names as Go writes them, big letters included | code and answers from the internet can be copied, and there is one rule to learn. Names in snake_case would need a second documentation |
| The list of Go's library is made ahead of time and embedded | reading Go's source takes seconds, the list 20 milliseconds |
| Bytes and lists out of Go values are copies, and changing them is refused | the change would be lost without a word |
| `zip.extract` checks every name before it writes the first file | an archive is input from a stranger |
| PBKDF2 for passwords | the best choice inside the standard library of Go 1.21 |

## 11. Known limits

- **Windows:** 0.3.1 ran on Windows 10 with a Turkish system. Everything passed except three network messages, fixed in 0.3.2 but not run there again yet. The 0.4.0 installer, `geer path`, `run`, `build` and `doctor` were tried under Wine, not on a real Windows yet. Not checked there yet: encrypted connections, files held open by other programs, the browser examples. **macOS:** cross-compiled only, never run.
- `web.get`, `web.download` and `net.connect_secure` were tested against local servers only.
- Calculations don't run in parallel (section 6).
- A list keeps the type of its first items: `[1, 2].append(2.5)` is refused. Names and record fields adapt, lists don't yet.
- `text.upper` and `lower` use general rules, so Turkish `i` becomes `I`.
- A function fits in a list (`fs = [f]`, `fs[0](1)`) but shows as `?` when printed.
- `go.` has no channels, no pointers to plain values and no types with parameters. Functions that need one say so. `geer lib` lists them at the end of a package.
- A Go function that takes two results back from a function (`bufio.SplitFunc`) only accepts a function of Go.
- The texts in `geer lib` are Go's own and in English only.
- `rt.Extend` keeps up to four grown texts in memory, also after the program has dropped them.
- `color` was not tried on a real Windows terminal yet.
- `[[0] * 3] * 2` holds the same inner list twice, like in Python.
- Only the first problem of a program is reported, and only its line, not its column.
- The installer isn't signed, so Windows may warn before it runs.
- Modules are files in one folder. No subfolders, no packages.

## 12. What could come next

1. Try the installer on a real Windows.
2. Silent traps like `[[0] * 3] * 2`, which holds the same list twice.
3. Columns in problems, then several problems at once. Editors underline whole lines today.
4. Calculations side by side, on all cores.
5. `geer test` and `geer format`. Multi IDE already has the rules for indentation in `src/format/geer.rs`.
6. A language server that reuses `check`, for other editors.
7. Subfolders for modules, sets, SQLite, a `draw` module for games and windows.

## 13. Installers

```
go run ./pack windows --ide path/to/multi-ide.exe  # dist/geer-<version>-setup.exe, needs makensis
go run ./pack linux                                # dist/geer-<version>-linux.tar.gz
```

`pack/main.go` works on any system, because it builds Go's own tools from the source of the installed Go. What comes out:

| Folder | Holds |
| --- | --- |
| `bin/` | `geer`, the only folder on the PATH |
| `engine/` | Go: `go`, `compile`, `link`, `asm`, and the source of the packages that `rt/` and `go.` use, for the three systems of `--for` |
| `ide/` | Multi IDE, only when `--ide` is given |
| `docs/`, `examples/` | for people, with Geer's license in `docs/` |

- `own_go` in `toolchain.go` looks for `../engine` next to `bin/`. With it, Geer ignores every other Go and its settings, and keeps Go's cache in Geer's own cache folder.
- A new package in `rt/` needs no change here: `pack` asks `go list` what is needed. The packages behind `go.` come from `golib.gz`, and `pack` refuses a list that was made with another Go.
- `pack/windows.nsi` deletes only what it can name, and folders called `engine`. Keep it that way: people install into strange places.
- Geer's own `LICENSE` is BSD 3-Clause, the owner's choice. Code from other projects may only come in when its license fits, and its text goes into `third_party/`.
- The packed Go keeps its `LICENSE` and `PATENTS` files. That is a condition of its license. `golib.gz` holds sentences from Go's documentation, so `third_party/go/LICENSE` stays in the repository for the same reason.
- The icon comes from `logo.svg`: `pack/geer.ico`, then `x86_64-w64-mingw32-windres -i geer.rc -O coff -o ../icon_windows_amd64.syso` inside `pack/`.

## 14. Editors

Multi IDE (the owner's Rust editor, which lives outside this repository) runs, checks and builds Geer programs. It sets `GEER_EDITOR=1`. Then:

- Places are written as `file.geer:3: message`, by `place` in `messages.go` and `Message` in `rt/tasks.go`.
- With a name that ends in `.geer` instead of `1`, the main file is called by that name. Multi IDE runs unsaved tabs from a hidden copy and puts the name of the tab there.
- `print` shows at once, although the output isn't a terminal.
- A failure goes to the same stream as the output, so the order stays right. Problems found before the program runs still go to the error stream.

`geer check --stdin path/name.geer` reads the program from standard input. The path only says where its other files are. Exit code 0 and lines with a place on standard output are notes about functions that nobody calls. Exit code 1 and a place on the error stream is a problem.

Multi IDE asks `geer version` when it can't read an answer, and tells its user when Geer is older than 0.4.

These forms are a promise to editors. Change them together with `src/linter/geer.rs` and `src/runner/terminal.rs` in Multi IDE.

## 15. Go's library

`go.package.Name` reaches 143 packages. A package goes by its last name (`go.http`), or by its whole path when two share a name (`go.crypto.rand`).

| File | Holds |
| --- | --- |
| `bridge/main.go` | makes `golib.gz` from Go's source: every exported name that is the same on Windows, Linux and macOS, with its type, first sentence and the Go version that brought it. `go run ./bridge --text` prints it |
| `golib.go` | reads the list, and says what a Go type is in Geer (`geer_type`) |
| `gocalls.go` | checks: names, calls, new values, fields, functions handed to Go. A `go_use` in `call_info.native` describes each use |
| `gocode.go` | Go code for a `go_use`, `from_go` and `to_go` for values |
| `rt/bridge.go` | the few helpers that need to run: errors, numbers that may not fit, lists of other types, calls back |

**After a new Go:** `go run ./bridge`, then `go test -run TestGoLibrary .`

**Types.** Texts, numbers, `bool`, lists and maps become Geer's own. Everything with a name in Go stays a Go value (`k_go`) with its methods. Where Geer needs a plain value, `go_plain` turns it into one, so `2 * go.time.Second` is a whole number. A list of the same item type shares its memory, others are copied.

**Shapes of results** (`plan` in `gocalls.go`): an error at the end becomes a failure. `(value, ok)` becomes a maybe, by the name of the second result. Several results become a record with Go's names, or `first`, `second`. `Read(p)` becomes `Read(count)`, and `Encrypt(dst, src)` becomes `Encrypt(src)`.

**Bytes that Go writes into.** Bytes never change in Geer. `bridge` follows Go's code to find functions that write into their input, and only the shapes above are offered. Go gets a copy of all bytes, except in `borrows` (`gocode.go`): there a call only looks, by its contract. Be strict when you add to it, because a write would hit read-only memory and end the program without a message.

**Waiting and calls back.** Packages in `waiting` (`bridge/main.go`) are called inside `rt.Wait`, so other tasks go on. Functions that Go calls there go through `rt.Back`, `BackError` or `Served`, which take the program's turn first. An own failure travels through Go as an error or a panic and comes out as the same failure with its line. On a goroutine of Go's own it is shown, and ends the program only if Go needs an answer: a failed certificate check must never count as a yes.

**`refused`** in `bridge/main.go` lists functions that would quietly do nothing in Geer, with a reason that has its own message (`go-no-...`).

Programs without `go.` don't pay for it: `rt.UseGo` links the parts that need reflection.
