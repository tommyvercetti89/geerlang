# Learn Geer

Geer has only eleven keywords, so it doesn't take long to learn. Read a lesson, type the example yourself, run it, then try the exercise. The answers are at the end.

## 1. Your first program

Make a file called `hello.geer` and write this in it:

```geer
print("Hello world")
```

In a terminal, go to the folder with the file and run it:

```
geer run hello.geer
```

You will see:

```text
Hello world
```

`print` shows whatever is inside its parentheses. Geer skips everything after a `#`, so use it for your own notes.

## 2. Names and values

`=` puts the value on the right into the name on the left.

```geer
name = "Ada"
age = 21
height = 1.68

print("{name} is {age}")
print("Next year: {age + 1}")
```

```text
Ada is 21
Next year: 22
```

- Anything in quotes is a text. Use `{ }` to put a value inside a text.
- A name always holds the same kind of value. If `age` is a number, it can't become a text later.
- `+ - * /` work as you expect. `//` divides without decimals and `%` gives the remainder: `7 // 2` is 3, `7 % 2` is 1.
- `age += 1` is a short way to write `age = age + 1`.

**Exercise:** Put a price and a quantity into two names, then print the total.

## 3. Asking the user

`input` shows a question and gives you the answer as a text.

```geer
name = input("Your name? ")
age = int(input("Your age? ")) or 0

print("Hi {name}, in 10 years you will be {age + 10}")
```

```text
Your name? Your age? Hi Ada, in 10 years you will be 46
```

`int` turns a text into a whole number. If the user types letters instead, `or 0` steps in and 0 is used. For numbers with decimals, write `number` instead of `int`.

**Exercise:** Ask for two numbers and print their sum.

## 4. Making decisions

`if` runs the lines below it when something is true. The line ends with `:` and the lines below are pushed in by four spaces.

```geer
score = 72

if score >= 85:
    print("Great")
else if score >= 50:
    print("Passed")
else:
    print("Failed")
```

```text
Passed
```

- Comparisons: `==` equal, `!=` not equal, `<`, `>`, `<=`, `>=`.
- `=` stores a value, `==` compares two. These get mixed up the most.
- Join conditions with `and` (both), `or` (either one) and `not` (the opposite).

**Exercise:** Print whether a number is even or odd. Hint: `%`

## 5. Repeating

Geer has one loop, `for`, and it comes in three forms.

```geer
for i in 1..3:
    print("Round {i}")

money = 100
for money > 20:
    money -= 30
print("{money} left")

n = 0
for:
    n += 1
    if n == 5:
        break
print("Stopped at {n}")
```

```text
Round 1
Round 2
Round 3
10 left
Stopped at 5
```

1. `for i in 1..3:` goes through a range. Both ends count.
2. `for money > 20:` repeats while the condition is true.
3. `for:` repeats forever, until a `break`.

`continue` stays in the loop. It skips the remaining lines and starts the next round.

**Exercise:** Add up all the numbers from 1 to 100.

## 6. Lists

A list keeps several values in order.

```geer
games = ["Portal", "Celeste"]
games.append("Hades")

print(games[0], len(games))
for game in games:
    print("- {game}")

print("Celeste" in games)
print(games.sort())
```

```text
Portal 3
- Portal
- Celeste
- Hades
true
["Celeste", "Hades", "Portal"]
```

- Counting starts at 0. `games[0]` is the first item, `games[-1]` the last.
- `append` adds to the end, `remove` takes an item out, `len` tells you how many there are.
- `sort` leaves the list alone and gives you a new, sorted one. To keep it, write `games = games.sort()`.

**Exercise:** Print the largest number in a list, and the average. Hint: `max`, `sum`

## 7. Maps and records

A map connects a key to a value, like a phone book.

```geer
ages = {"Ada": 36, "Alan": 41}
ages["Grace"] = 85

print(ages["Ada"])
print(ages["Linus"] or 0)
for name, age in ages:
    print("{name}: {age}")
```

```text
36
0
Ada: 36
Alan: 41
Grace: 85
```

A record collects the details of one thing. Its keys have no quotes, and you reach a value with a dot.

```geer
player = {name: "Ada", level: 3}
player.level += 1
print("{player.name}, level {player.level}")
```

```text
Ada, level 4
```

**Exercise:** Use a map to count how often each letter appears in `"banana"`.

## 8. Functions

A function is a job with a name. Write it once, call it as often as you like.

```geer
fn area(width, height):
    return width * height

fn greet(name):
    print("Hello {name}")

print(area(3, 4))
greet("Ada")
```

```text
12
Hello Ada
```

- The names in the `fn` line hold the values you give to the function.
- `return` hands back the result and ends the function.
- A function can read names from outside but can't change them. Hand back the new value with `return`.
- `"Ada".greet()` is the same as `greet("Ada")`.

**Exercise:** Write a function that returns the square of a number.

## 9. Handling failures

Some things can fail: a file is missing, the user types letters, a list runs out. `or` gives a fallback when that happens.

```geer
notes = file.read("missing.txt") or "no notes found"
print(notes)

numbers = [1, 2, 3]
print(numbers[10] or -1)
```

```text
no notes found
-1
```

When a program stops with a problem, read the message. It names the line, then the problem, and often the fix. For a longer explanation, run `geer explain`.

**Exercise:** Keep asking until the user types a valid number. Hint: `for:` and `break`

## 10. Modules

Modules are ready-made toolboxes. There is nothing to import. Write the module's name, a dot, and what you need.

```geer
file.write("note.txt", "Learning Geer")
print(file.read("note.txt"))

print("hello".upper(), "a,b,c".split(","))
print(math.sqrt(16))
print(crypto.sha256("geer")[0..7])
```

```text
Learning Geer
HELLO ["a", "b", "c"]
4
0d1deddc
```

| Module | What it is for |
| --- | --- |
| `file` | reading, writing and moving files |
| `text` | working with texts |
| `web` | getting pages and files from the internet |
| `json` | reading and writing JSON |
| `time` | clock, date, waiting |
| `math` | mathematics |
| `crypto` | hashes and encodings |
| `system` | the computer and other programs |
| `net` | networks and ports |
| `csv` | tables, the way spreadsheets save them |
| `zip` | archives |
| `url` | web addresses |
| `stats` | mean, median, counting |
| `color` | colors in the terminal |

To see what a module holds, ask in the terminal: `geer lib file`. `geer lib` alone shows everything.

There is much more behind `go.`, the library of the language that Geer is built on. Write what Go code says, with `go.` in front.

```geer
print(go.strings.Repeat("ab", 3))
print(go.time.Date(2026, 12, 25, 0, 0, 0, 0, go.time.UTC).Weekday())
```

```text
ababab
Friday
```

## 11. Nothing there: none

What do you return when you didn't find what you were looking for? `none` means "there is nothing here".

```geer
fn find_age(people, name):
    for p in people:
        if p.name == name:
            return p.age
    return none

people = [{name: "Ada", age: 36}]
age = find_age(people, "Bob")

if age == none:
    print("Bob is not on the list")
print(find_age(people, "Ada") or 0)
```

```text
Bob is not on the list
36
```

If you try to work with something that is none, the program stops and tells you which one was empty. Check it with `!= none` first, or give a fallback with `or`.

**Exercise:** Write a function that returns the first negative number in a list, or none.

## 12. Splitting a program into files

When a program grows, move functions to another file. Make a file called `tools.geer`:

```geer
fn shout(text):
    return text.upper() + "!"
```

Use it by name in `main.geer`, in the same folder:

```
print(tools.shout("hello"))
```

Run `geer run main.geer` and Geer finds the other file by itself:

```text
HELLO!
```

## 13. Two programs talking: sockets

Programs on a network talk through sockets. One listens, the other connects. First `server.geer`:

```geer
server = net.listen(9000)
print("Waiting")
for client in server:
    name = client.read_line()
    client.send("Hello {name}\n")
    client.close()
```

Then `client.geer`, in another terminal:

```geer
c = net.connect("127.0.0.1", 9000)
c.send("Ada\n")
print(c.read_line())
c.close()
```

The second terminal shows:

```text
Hello Ada
```

`127.0.0.1` is your own computer. `net.listen(9000)` is open to it alone, so nobody can connect from outside. Stop the server with Ctrl+C.

**Exercise:** Let the server also say how many letters the name has.

## 14. Several things at once

A program waits until a site answers. When you have ten sites to look at, ask them all together instead of waiting in line.

```geer
fn visit(name):
    time.sleep(1)
    return "{name} answered"

print(["a", "b", "c"].together(visit))
```

```text
["a answered", "b answered", "c answered"]
```

Each of the three takes a second, but the whole program takes one second too. `together` runs the function for every item at the same time and gives the results in order.

**Exercise:** Write `map` instead of `together` and see how long it takes.

## 15. Your own website

Make a file called `site.geer`:

```geer
visits = []

fn answer(request):
    visits.append(request.path())
    if request.path() == "/":
        return web.html("<h1>Hello!</h1> Visit number {len(visits)}")
    return web.reply(404, "Nothing here")

print("Open http://localhost:8080")
web.serve(8080, answer)
```

Run it, open `http://localhost:8080` in a browser and reload the page. The number goes up. The function runs once per visit, and what it returns goes to the browser.

**Exercise:** Let `/clock` show the time. Hint: `time.clock()`

## Project: a to-do list

This program uses everything so far. It keeps the list in a file, so nothing is lost when you close it.

```geer
path = "todo.txt"
todos = []
if file.exists(path):
    todos = file.lines(path)

for:
    for i, todo in todos:
        print("{i + 1}. {todo}")
    answer = input("New task, number of a finished one, or q: ").trim()
    if answer == "q":
        break
    spot = int(answer) or 0
    if 1 <= spot <= len(todos):
        done = todos.remove_at(spot - 1)
        print("Done: {done}")
    else if answer != "":
        todos.append(answer)
    file.write(path, todos.join("\n"))
```

Type "Practice Geer", "Buy bread", "2" and "q". The second task is finished and the first one stays on the list.

To give it to someone else, turn it into a single file. They don't need Geer or Go:

```
geer build todo.geer
```

## Answers

Yours may look different. If it gives the right result, it is right.

**Lesson 2**

```geer
price = 25
count = 4
print("Total {price * count}")
```

**Lesson 3**

```geer
a = number(input("First number: ")) or 0
b = number(input("Second number: ")) or 0
print("Sum {a + b}")
```

**Lesson 4**

```geer
n = 7
if n % 2 == 0:
    print("Even")
else:
    print("Odd")
```

**Lesson 5**

```geer
total = 0
for i in 1..100:
    total += i
print(total)
```

**Lesson 6**

```geer
numbers = [4, 9, 2]
print(max(numbers), sum(numbers) / len(numbers))
```

**Lesson 7**

```geer
counts = {}
for letter in "banana":
    counts[letter] = (counts[letter] or 0) + 1
print(counts)
```

**Lesson 8**

```geer
fn square(n):
    return n * n

print(square(9))
```

**Lesson 9**

```geer
for:
    age = int(input("Your age: ")) or -1
    if age >= 0:
        break
    print("Digits only")
print("Age {age}")
```

**Lesson 11**

```geer
fn first_negative(numbers):
    for n in numbers:
        if n < 0:
            return n
    return none

print(first_negative([4, -2, 7]), first_negative([1]))
```

**Lesson 13**

Change the `client.send` line of the server to this:

```
    client.send("Hello {name}, your name has {len(name)} letters\n")
```

**Lesson 15**

In `answer`, add this before the 404 line:

```
    if request.path() == "/clock":
        return web.html(time.clock())
```
