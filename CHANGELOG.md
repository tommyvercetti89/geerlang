# Changelog

Newest first. Every addition, removal and fix gets a line here.

## 0.5.0 (2026-12-25)

Added
- Go's own library: `go.strings.Repeat("ab", 3)`, `go.http.Get(...)`, `go.big.NewInt(2)`. 143 packages, about 10 800 functions, methods, fields and values, written as in Go with `go.` in front. Calls compile to plain Go calls. Errors become failures that `or` catches, `(value, ok)` becomes a value or none, several results become a record, and own functions can be handed to Go.
- `geer lib` shows everything a program can use, with types and a sentence for each, and searches. It works without a network.
- Modules `csv`, `zip`, `url`, `stats` and `color`.
- `web.request` with method, headers, body and time limit. It gives the status next to the text, also for 404.
- `text.wrap`, `text.table`, `file.changed`, `file.temp_folder`.
- `examples/certificate.geer`.

Changed
- `sort` is about eighteen times faster on 2 million numbers, and about four times faster with a function.
- `s += "x"` in a loop no longer copies the whole text every time. 200 000 rounds went from 1.6 seconds to 3 thousandths of a second. The same goes for bytes, and for texts in records and maps.
- The installers carry the source of all packages that `go.` offers, so they are bigger.

Fixed
- A named Geer function in a record field can now be called directly, just like a Go function in a field. A declared function of the same field name still wins. The receiver is evaluated before the arguments.

For the public repository
- A license: BSD 3-Clause, the same kind that Go uses. It lies in `docs/` of the installers too.
- `.gitattributes`, so that a clone on Windows keeps the line endings that `install.sh` needs.
- The license of Go, because `golib.gz` holds sentences from Go's documentation.
- The lessons use Ada in every example.

Take care
- `csv`, `zip`, `url`, `stats`, `color` and `go` are module names now. A file of your own with one of these names isn't found any more, give it another one. Variables with these names still work.

## 0.4.1 (2026-12-25)

Fixed (found by the owner while writing his first loop in Multi IDE)
- `for d in range 1..99:` only said "I didn't expect 1 here", and `range (1..99)` explained the two dots that were already there. Both now say that the word range is too much.
- `range(1, 10)` is answered with the same range in Geer, `1..9`, with the user's own names and numbers.
- In Multi IDE, a problem in an unsaved tab carried the name of a hidden file, and its link led nowhere. `GEER_EDITOR` can now hold the name to show.
- Multi IDE says so when it finds a Geer that is too old for live checks. It used to stay silent.

## 0.4.0 (2026-12-25)

Added
- An installer for Windows and a package for Linux. They bring their own small Go, so Geer works without anything else and without a network. `go run ./pack` makes them.
- `geer doctor` checks everything Geer needs and gets the engine ready.
- `geer build --out` chooses the name and the folder of the finished program.
- `geer check --stdin` reads a program that isn't saved yet, for editors.
- `GEER_EDITOR=1`: places that editors can turn into links, prints that show at once, output and failures in the right order.
- `geer path add` and `geer path remove`, for the Windows installer.
- An icon for `geer.exe`.
- The first run says why it takes longer.
- Multi IDE knows Geer: colors, running, live checks, building for other systems, formatting.

Changed
- Geer prefers the Go that came with it over the one on the PATH, and never lets Go use the network.

## 0.3.2 (2026-12-23)

Fixed (all found on the first Windows run, on a Turkish system)
- A refused connection and a busy port gave a general message, because the engine searched for English words in the system's error text. It now goes by error number.
- A connection that the other side cut off on Windows is recognised in every language.
- A file that another program holds open now gives the "not allowed" message with that hint.

Changed
- The tests build the compiler once and run in parallel where they can.

## 0.3.1 (2026-12-23)

Added
- A long chain can go on in the next lines, when each of them starts with `.name`.

## 0.3.0 (2026-12-23)

Added
- Several things at once: `xs.together(f)`, `start(f)`, `task.wait()`, `task.done()`, `server.serve(f)`.
- Web server: `web.serve`, requests, `web.html`, `web.json`, `web.reply`, `web.redirect`, `web.file`, `web.escape`.
- `regex` module and raw texts: `r"\d+"`.
- Functions without a name inside built-ins: `people.sort(fn(p): p.age)`.
- Default values: `fn greet(name, greeting = "Hello")`. A default list is fresh for every call.
- `crypto.hash_password`, `crypto.check_password`, `crypto.encrypt`, `crypto.decrypt`.
- `time.format`, `time.parse`, `time.add_days`, `time.days_between`, `time.weekday`.
- `unique`.
- `AGENTS.md`, this file, and a test that keeps both up to date.

Changed
- `x or fallback` is allowed for every input of a function, because another call may hand over none.

Fixed
- Type inference started over forever when a function calls itself before its first decimal result.
- A bare `return` next to `return none` produced Go code that didn't compile. It now has its own message.
- A pattern like `"[0-9]{3}"` would have quietly become `[0-9]3`. It is now a mistake with a hint.

## 0.2.0 (2026-12-23)

Added
- `none`, with trees, linked lists and records that contain their own kind.
- Programs of several files, without imports.
- `bytes`, binary files, and `& | ^ ~ << >>`.
- Sockets: TCP, UDP, encrypted connections, and servers.
- The keyword `continue`, the 11th.

Changed
- Every loop has its own names. They no longer clash with names of earlier loops.
- Record fields adapt to decimals and none, like names do.

Fixed
- Two loops using the same name for different kinds of values were refused.
- `x or print(...)` on its own line was refused when `x` gave a value.

## 0.1.0 (2026-12-23)

- First version: ten keywords, type inference, Go backend, messages in English and Turkish, `geer explain`, built-ins, and the modules `text`, `file`, `web`, `json`, `time`, `math`, `crypto`, `system` and `net`.
- Fixed before release: when input ended, `or` caught it, and "ask again" loops never stopped.
