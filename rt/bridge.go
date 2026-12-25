package rt

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"
)

// This file is what stands between a program and Go's own library: go.strings.Repeat and
// the like. A call that looks the same on both sides never comes through here.

// go_values knows how to handle values of Go types. Only programs that use Go's library
// set it, so the others stay as small as they were.
var go_values struct {
	same func(a, b any) bool
	text func(v any) string
	json func(b *strings.Builder, v any)
}

// UseGo gets a program ready for Go's library. A panic there becomes a normal failure.
func UseGo() { go_values.same, go_values.text, go_values.json = go_same, go_text, go_json }

// Direct is set by programs that write to go.os.Stdout themselves, so that everything
// comes out in order. ShareInput does the same for go.os.Stdin.
var (
	Direct     bool
	ShareInput bool
)

// ---- errors ----

// carried is a failure of the program on its way through Go code that only knows errors.
type carried struct{ e *Err }

func (c *carried) Error() string { return c.e.Text() }

// go_error turns an error of Go into a failure that `or` can catch.
//
//go:noinline
func go_error(err error) {
	var own *carried
	if errors.As(err, &own) {
		panic(own.e)
	}
	if err == io.EOF {
		Fail("go-end")
	}
	var path *fs.PathError
	if errors.As(err, &path) && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) || errors.Is(err, fs.ErrExist)) {
		file_fail(path.Path, err)
	}
	Fail("go-error", short(err.Error()))
}

func short(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > 300 {
		return string(r[:300]) + "..."
	}
	return text
}

func Check(err error) {
	if err != nil {
		go_error(err)
	}
}

func Try[T any](v T, err error) T {
	if err != nil {
		go_error(err)
	}
	return v
}

// TryPart keeps what came together with the end of the input, like a last line without
// a line break.
func TryPart[T ~string | ~[]byte](v T, err error) T {
	CheckPart(len(v), err)
	return v
}

func CheckPart(n int, err error) {
	if err != nil && !(err == io.EOF && n > 0) {
		go_error(err)
	}
}

// ErrorText shows an error to the program: its text, or none.
func ErrorText(err error) Maybe[string] {
	if err == nil {
		return Maybe[string]{}
	}
	return Maybe[string]{short(err.Error()), true}
}

func MakeError(text Maybe[string]) error {
	if !text.Has {
		return nil
	}
	return errors.New(text.V)
}

// as_failure is the failure behind a panic. Panics of the engine itself stay what they are.
func as_failure(r any) *Err {
	if e, ok := r.(*Err); ok {
		return e
	}
	if go_values.same == nil {
		panic(r)
	}
	text := fmt.Sprint(r)
	if _, ok := r.(runtime.Error); ok && strings.Contains(text, "nil pointer") {
		return &Err{Code: "go-nil"}
	}
	return &Err{Code: "go-panic", Args: []any{short(text)}}
}

// ---- functions of the program that Go calls ----

// Begun marks that Go may call the program back at any time, from another place.
func Begun[T any](f T) T {
	Begin()
	return f
}

// Guard runs a function of the program for Go code that wants an error when it fails.
func Guard(body func()) (err error) {
	depth := Depth
	defer func() {
		if r := recover(); r != nil {
			e := as_failure(r)
			e.remember_line()
			Depth = depth
			err = &carried{e}
		}
	}()
	body()
	return nil
}

// take_turn gets the program's turn back for a function that Go calls during a Wait.
func take_turn() (give_back func()) {
	if !many {
		return func() {}
	}
	world.Lock()
	depth, last := Depth, last_failure
	Depth = 0
	return func() {
		Depth, last_failure = depth, last
		world.Unlock()
	}
}

func BackError(body func()) error {
	defer take_turn()()
	return Guard(body)
}

// Back runs a function of the program that can't tell Go about a failure. If the program
// is waiting for this very call, the failure ends up there. Otherwise it is shown, and when
// Go needs an answer that isn't there, the program has to end.
func Back(body func(), answers bool) {
	err := BackError(body)
	if err == nil {
		return
	}
	e := err.(*carried).e
	if waited_for() {
		panic(e)
	}
	complain(e.Message())
	if answers {
		Exit(1)
	}
}

// Served is Back for one visitor of a web server. It is false when the visitor needs an apology.
func Served(body func()) bool {
	err := BackError(body)
	if err != nil {
		complain(err.(*carried).e.Message())
	}
	return err == nil
}

// waited_for looks whether this call came from Wait, or from a goroutine of Go's own.
func waited_for() bool {
	spots := make([]uintptr, 512)
	frames := runtime.CallersFrames(spots[:runtime.Callers(2, spots)])
	for {
		frame, more := frames.Next()
		if frame.Function == "geer/rt.Wait" {
			return true
		}
		if !more {
			return false
		}
	}
}

// ---- numbers ----

type go_whole interface {
	~int8 | ~int16 | ~int32 | ~uint8 | ~uint16 | ~uint32 | ~uint | ~uint64 | ~uintptr
}

// Fit puts a whole number into a smaller type of Go, or says that it doesn't fit.
func Fit[T go_whole](n int64) T {
	v := T(n)
	if int64(v) != n || n < 0 && v > 0 {
		no_fit(n, fmt.Sprintf("%T", v))
	}
	return v
}

//go:noinline
func no_fit(n int64, kind string) { Fail("go-fit", n, kind) }

func Int(n int64) int {
	if int64(int(n)) != n {
		no_fit(n, "int")
	}
	return int(n)
}

// Whole is the way back from Go's biggest numbers.
func Whole[T ~uint | ~uint64 | ~uintptr](v T) int64 {
	if uint64(v) > 1<<63-1 {
		overflow()
	}
	return int64(v)
}

// Rune gives the number of a single character.
func Rune(s string) rune {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 || size != len(s) {
		Fail("go-rune", ShowIn(s))
	}
	return r
}

// Size is a count of bytes to read.
func Size(n int64) int {
	if n < 0 {
		Fail("negative", n)
	}
	return Int(n)
}

// ---- lists and maps ----

// Borrow lets Go look at the bytes of a text without a copy. Only for calls that neither
// write into them nor keep them.
func Borrow[T ~string](s T) []byte { return unsafe.Slice(unsafe.StringData(string(s)), len(s)) }

func Wrap[T any](s []T) *List[T] { return &List[T]{s} }

func CopyOf[T any](s []T) []T { return append([]T{}, s...) }

func FromSlice[T, G any](s []T, change func(T) G) *List[G] {
	r := make([]G, len(s))
	for i, v := range s {
		r[i] = change(v)
	}
	return &List[G]{r}
}

func ToSlice[G, T any](l *List[G], change func(G) T) []T {
	r := make([]T, len(l.V))
	for i, v := range l.V {
		r[i] = change(v)
	}
	return r
}

// FromInts and ToInts share the memory where int has 64 bits, as on every system Geer
// builds for. So go.slices.Sort and go.sort.Ints work on the list itself.
func FromInts(s []int) *List[int64] {
	if strconv.IntSize == 64 {
		return &List[int64]{unsafe.Slice((*int64)(unsafe.Pointer(unsafe.SliceData(s))), len(s))}
	}
	return FromSlice(s, func(n int) int64 { return int64(n) })
}

func ToInts(l *List[int64]) []int {
	if strconv.IntSize == 64 {
		return unsafe.Slice((*int)(unsafe.Pointer(unsafe.SliceData(l.V))), len(l.V))
	}
	return ToSlice(l, Int)
}

// Exactly checks a list that goes into a Go array.
func Exactly[T any](s []T, n int) []T {
	if len(s) != n {
		Fail("go-size", n, len(s))
	}
	return s
}

func FromSeq[T, G any](seq func(func(T) bool), change func(T) G) *List[G] {
	r := []G{}
	seq(func(v T) bool { r = append(r, change(v)); return true })
	return &List[G]{r}
}

func ToSeq[G, T any](l *List[G], change func(G) T) func(func(T) bool) {
	return func(yield func(T) bool) {
		for _, v := range l.V {
			if !yield(change(v)) {
				return
			}
		}
	}
}

// FromMap sorts the keys, because a map of Go has no order.
func FromMap[K comparable, V any, A Ordered, B any](m map[K]V, key func(K) A, value func(V) B) *Map[A, B] {
	type pair struct {
		k A
		v V
	}
	pairs := make([]pair, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, pair{key(k), v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].k < pairs[j].k })
	r := NewMap[A, B]()
	for _, p := range pairs {
		r.Put(p.k, value(p.v))
	}
	return r
}

func ToMap[A comparable, B any, K comparable, V any](m *Map[A, B], key func(A) K, value func(B) V) map[K]V {
	r := make(map[K]V, len(m.spots))
	m.each(func(_ bool, k A, v B) { r[key(k)] = value(v) })
	return r
}

// ---- values of any type ----

// ToAny gives Go a value it understands: lists become slices, records and maps become maps.
func ToAny(v any) any {
	switch x := v.(type) {
	case nil, string, int64, float64, bool:
		return v
	case Bytes:
		return []byte(x)
	case hollow:
		inner, has := x.open()
		if !has {
			return nil
		}
		return ToAny(inner)
	case Data:
		return ToAny(x.V)
	case interface{ to_any() any }:
		return x.to_any()
	case Record:
		if !enter_record(x) {
			Fail("circle")
		}
		defer delete(open_records, x)
		names, values := x.Fields()
		r := make(map[string]any, len(names))
		for i, name := range names {
			r[name] = ToAny(values[i])
		}
		return r
	}
	return v
}

func (l *List[T]) to_any() any {
	switch any(l.V).(type) {
	case []string, []int64, []float64, []bool:
		return l.V
	}
	return ToSlice(l, func(v T) any { return ToAny(v) })
}

func (m *Map[K, V]) to_any() any {
	r := make(map[K]any, len(m.spots))
	m.each(func(_ bool, k K, v V) { r[k] = ToAny(v) })
	return r
}

// FromAny is the way back for values whose type only shows while running.
func FromAny(v any) Data {
	switch x := v.(type) {
	case nil:
		return Data{}
	case Data:
		return x
	case string, bool, int64, float64:
		return Data{x}
	case []byte:
		if !utf8.Valid(x) {
			Fail("not-text")
		}
		return Data{string(x)}
	case error:
		return Data{x.Error()}
	case time.Time:
		return Data{go_text(x)}
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return Data{r.Int()}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return Data{Whole(r.Uint())}
	case reflect.Float32, reflect.Float64:
		return Data{r.Float()}
	case reflect.Bool:
		return Data{r.Bool()}
	case reflect.String:
		return Data{r.String()}
	case reflect.Slice, reflect.Array:
		l := &List[Data]{make([]Data, r.Len())}
		for i := range l.V {
			l.V[i] = FromAny(r.Index(i).Interface())
		}
		return Data{l}
	case reflect.Map:
		if r.Type().Key().Kind() != reflect.String {
			break
		}
		keys := r.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		m := NewMap[string, Data]()
		for _, k := range keys {
			m.Put(k.String(), FromAny(r.MapIndex(k).Interface()))
		}
		return Data{m}
	}
	Fail("go-any", fmt.Sprintf("%T", v))
	return Data{}
}

// go_same compares two Go values. Times and big numbers have a method for that.
func go_same(a, b any) bool {
	x, y := reflect.ValueOf(a), reflect.ValueOf(b)
	if !x.IsValid() || !y.IsValid() || x.Type() != y.Type() {
		return !x.IsValid() && !y.IsValid()
	}
	if x.Comparable() && a == b {
		return true
	}
	if x.Kind() == reflect.Pointer && (x.IsNil() || y.IsNil()) {
		return false
	}
	// The names stand here one by one, because Go then leaves other methods out of the program.
	for _, m := range []reflect.Value{x.MethodByName("Equal"), x.MethodByName("Cmp"), x.MethodByName("Compare")} {
		if !m.IsValid() || m.Type().NumIn() != 1 || m.Type().In(0) != y.Type() || m.Type().NumOut() != 1 {
			continue
		}
		switch r := m.Call([]reflect.Value{y})[0]; r.Kind() {
		case reflect.Bool:
			return r.Bool()
		case reflect.Int:
			return r.Int() == 0
		}
	}
	return x.Kind() == reflect.Slice && reflect.DeepEqual(a, b)
}

// go_text shows a value of a Go type.
func go_text(v any) (text string) {
	switch x := v.(type) {
	case nil:
		return "none"
	case struct{}: // a function of the program
		return "?"
	case time.Time:
		return x.Format("2006-01-02 15:04:05")
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func, reflect.Interface:
		if r.IsNil() {
			return "none"
		}
	}
	switch x := v.(type) {
	case error:
		return x.Error()
	case fmt.Stringer:
		return x.String()
	}
	switch r.Kind() {
	case reflect.Func:
		return "function"
	case reflect.Pointer, reflect.Struct:
		return strings.TrimPrefix(fmt.Sprintf("%T", v), "*") + "{...}"
	}
	return fmt.Sprint(v)
}

func go_json(b *strings.Builder, v any) {
	if t, ok := v.(time.Time); ok {
		b.WriteString(json_text(t.Format(time.RFC3339)))
		return
	}
	switch reflect.ValueOf(v).Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		fmt.Fprintf(b, "%d", v)
	default:
		b.WriteString(json_text(go_text(v)))
	}
}
