package rt

import (
	"fmt"
	"strings"
	"sync"
)

// Tasks take turns: only one runs Geer code at any moment, and it hands over only
// while it waits (for the network, a timer, a program, another task). So nothing can
// change under a program's feet between two waits, and Geer needs no locks.
var (
	world    sync.Mutex // held by the task that is running
	many     bool       // false until a program starts its first task
	pending  []waitable // tasks nobody has waited for yet
	finished sync.WaitGroup
)

type waitable interface{ failure() *Err }

// Begin turns the turn-taking on. Programs with a single task never pay for it.
func Begin() {
	if !many {
		many = true
		world.Lock()
	}
}

// Wait runs something slow that touches no Geer values, and lets other tasks go on.
func Wait(slow func()) {
	if !many {
		slow()
		return
	}
	depth, last := Depth, last_failure
	world.Unlock()
	defer func() {
		world.Lock()
		Depth, last_failure = depth, last
	}()
	slow()
}

// RunTask runs Geer code as its own task and gives back the failure that ended it, if any.
// It must be called on a new goroutine, after the caller has gone into Wait or moved on.
func RunTask(body func()) (failed *Err) {
	world.Lock()
	defer world.Unlock()
	defer func() {
		if r := recover(); r != nil {
			e := as_failure(r)
			e.remember_line()
			failed = e
		}
	}()
	Depth, last_failure = 0, ""
	body()
	return nil
}

// Report shows a failure that must not end the program, like one visitor's of a server.
func Report(e *Err) { complain(e.Message()) }

// Together runs f on every item, up to limit at the same time. Results keep their order.
func Together[T, R any](l *List[T], f func(T) R, limit int64) *List[R] {
	if limit < 1 {
		Fail("task-limit", limit)
	}
	Begin()
	items := append([]T{}, l.V...)
	results := make([]R, len(items))
	failures := make([]*Err, len(items))
	Wait(func() {
		seats := make(chan bool, limit)
		var group sync.WaitGroup
		for i := range items {
			seats <- true
			group.Add(1)
			go func(i int) {
				defer func() { <-seats; group.Done() }()
				failures[i] = RunTask(func() { results[i] = f(items[i]) })
			}(i)
		}
		group.Wait()
	})
	for _, e := range failures {
		if e != nil {
			panic(e)
		}
	}
	return &List[R]{results}
}

// Task is work that goes on in the background.
type Task[T any] struct {
	value  T
	failed *Err
	done   chan bool
	seen   bool
}

func Start[T any](f func() T) *Task[T] {
	Begin()
	t := &Task[T]{done: make(chan bool)}
	keep := pending[:0]
	for _, s := range pending { // forget what ended well
		if k, ok := s.(interface{ over() bool }); !ok || !k.over() || s.failure() != nil {
			keep = append(keep, s)
		}
	}
	pending = append(keep, t)
	finished.Add(1)
	go func() {
		defer finished.Done()
		defer close(t.done)
		t.failed = RunTask(func() { t.value = f() })
	}()
	return t
}

func StartWith[A, T any](f func(A) T, a A) *Task[T] { return Start(func() T { return f(a) }) }

func (t *Task[T]) over() bool {
	select {
	case <-t.done:
		return true
	default:
		return false
	}
}

func (t *Task[T]) failure() *Err {
	if t.seen {
		return nil
	}
	return t.failed
}

// Wait gives the task's result. If the task failed, it fails here again.
func (t *Task[T]) Wait() T {
	Flush()
	Wait(func() { <-t.done })
	t.seen = true
	if t.failed != nil {
		panic(t.failed)
	}
	return t.value
}

func (t *Task[T]) Done() bool { return t.over() }

func (t *Task[T]) GeerText() string {
	if t.over() {
		return "finished task"
	}
	return "running task"
}

// finish lets every started task end before the program does, and shows failures nobody saw.
func finish() {
	if !many {
		return
	}
	out.Flush()
	Wait(finished.Wait)
	for _, t := range pending {
		if e := t.failure(); e != nil {
			panic(e)
		}
	}
}

// remember_line stores where a failure happened, because its own stack is gone later.
func (e *Err) remember_line() {
	if e.line == 0 {
		e.file, e.line = find_line()
	}
}

// Message is the full text with file and line in front.
func (e *Err) Message() string {
	if editor != "" { // a place that editors can turn into a link
		file := e.file
		if file == ".geer" || file == "" {
			file = editor
		}
		return fmt.Sprintf("%s:%d: %s", file, e.line, e.Text())
	}
	word := "Line"
	if Lang == "tr" {
		word = "Satır"
	}
	if e.file != ".geer" && e.file != "" { // the main file has no name here
		word = e.file + ", " + strings.ToLower(word)
	}
	return fmt.Sprintf("%s %d: %s", word, e.line, e.Text())
}
