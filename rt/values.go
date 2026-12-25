package rt

import (
	"cmp"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

// List is shared, not copied, when it is passed around. Same as Python.
type List[T any] struct{ V []T }

func NewList[T any](items ...T) *List[T] { return &List[T]{items} }

func (l *List[T]) At(i int64) T {
	if uint64(i) < uint64(len(l.V)) {
		return l.V[i]
	}
	return l.V[l.spot(i)]
}

func (l *List[T]) Set(i int64, v T) {
	if uint64(i) < uint64(len(l.V)) {
		l.V[i] = v
		return
	}
	l.V[l.spot(i)] = v
}

//go:noinline
func (l *List[T]) spot(i int64) int64 {
	n := int64(len(l.V))
	if i < 0 && i >= -n {
		return i + n
	}
	if n == 0 {
		Fail("list-empty")
	}
	if n == 1 {
		Fail("list-one", i)
	}
	Fail("list-index", n, i, n-1)
	return 0
}

func (l *List[T]) Append(v T) { l.V = append(l.V, v) }

func Insert[T any](l *List[T], i int64, v T) {
	n := int64(len(l.V))
	if i < 0 {
		i += n
	}
	if i < 0 || i > n {
		Fail("list-index", n, i, n-1)
	}
	l.V = append(l.V, v)
	copy(l.V[i+1:], l.V[i:])
	l.V[i] = v
}

func Pop[T any](l *List[T]) T {
	if len(l.V) == 0 {
		Fail("list-empty")
	}
	v := l.V[len(l.V)-1]
	l.V = l.V[:len(l.V)-1]
	return v
}

func RemoveAt[T any](l *List[T], i int64) T {
	v := l.At(i)
	if i < 0 {
		i += int64(len(l.V))
	}
	l.V = append(l.V[:i], l.V[i+1:]...)
	return v
}

func Remove[T any](l *List[T], v T) {
	i := Find(l, v)
	if i < 0 {
		Fail("not-found", ShowIn(v))
	}
	RemoveAt(l, i)
}

func Find[T any](l *List[T], v T) int64 {
	for i, item := range l.V {
		if Eq(item, v) {
			return int64(i)
		}
	}
	return -1
}

func Contains[T any](l *List[T], v T) bool { return Find(l, v) >= 0 }

func Concat[T any](a, b *List[T]) *List[T] {
	v := make([]T, 0, len(a.V)+len(b.V))
	return &List[T]{append(append(v, a.V...), b.V...)}
}

func RepeatList[T any](a *List[T], n int64) *List[T] {
	v := make([]T, 0, len(a.V)*int(max(n, 0)))
	for ; n > 0; n-- {
		v = append(v, a.V...)
	}
	return &List[T]{v}
}

// bounds turns a..b (both ends included) into Go's half-open form.
func bounds(n, a, b int64) (int64, int64) {
	if b < a {
		return 0, 0
	}
	if a < 0 || b >= n {
		Fail("slice", n, a, b)
	}
	return a, b + 1
}

func Slice[T any](l *List[T], a, b int64) *List[T] {
	from, to := bounds(int64(len(l.V)), a, b)
	return &List[T]{append([]T{}, l.V[from:to]...)}
}

func Range(a, b int64) *List[int64] {
	v := []int64{}
	for i := a; i <= b; i++ {
		v = append(v, i)
	}
	return &List[int64]{v}
}

// Sort needs no care for equal items, because nobody can tell them apart.
func Sort[T Ordered](l *List[T]) *List[T] {
	r := append([]T{}, l.V...)
	slices.Sort(r)
	return &List[T]{r}
}

func SortBy[T any, K Ordered](l *List[T], key func(T) K) *List[T] {
	type pair struct {
		k K
		v T
	}
	pairs := make([]pair, len(l.V))
	for i, v := range l.V {
		pairs[i] = pair{key(v), v}
	}
	slices.SortStableFunc(pairs, func(a, b pair) int { return cmp.Compare(a.k, b.k) })
	r := make([]T, len(pairs))
	for i, p := range pairs {
		r[i] = p.v
	}
	return &List[T]{r}
}

func Reverse[T any](l *List[T]) *List[T] {
	n := len(l.V)
	r := make([]T, n)
	for i, v := range l.V {
		r[n-1-i] = v
	}
	return &List[T]{r}
}

func MapList[T, R any](l *List[T], f func(T) R) *List[R] {
	r := make([]R, 0, len(l.V))
	for _, v := range l.V {
		r = append(r, f(v))
	}
	return &List[R]{r}
}

func Filter[T any](l *List[T], f func(T) bool) *List[T] {
	r := []T{}
	for _, v := range l.V {
		if f(v) {
			r = append(r, v)
		}
	}
	return &List[T]{r}
}

func SumInt(l *List[int64]) int64 {
	var t int64
	for _, v := range l.V {
		t = Add(t, v)
	}
	return t
}

func SumFloat(l *List[float64]) float64 {
	var t float64
	for _, v := range l.V {
		t += v
	}
	return t
}

func MinList[T Ordered](l *List[T]) T {
	if len(l.V) == 0 {
		Fail("list-empty")
	}
	m := l.V[0]
	for _, v := range l.V {
		m = Min(m, v)
	}
	return m
}

func MaxList[T Ordered](l *List[T]) T {
	if len(l.V) == 0 {
		Fail("list-empty")
	}
	m := l.V[0]
	for _, v := range l.V {
		m = Max(m, v)
	}
	return m
}

func Pick[T any](l *List[T]) T {
	if len(l.V) == 0 {
		Fail("list-empty")
	}
	return l.V[rand.Intn(len(l.V))]
}

func Shuffle[T any](l *List[T]) *List[T] {
	r := append([]T{}, l.V...)
	rand.Shuffle(len(r), func(i, j int) { r[i], r[j] = r[j], r[i] })
	return &List[T]{r}
}

// Map remembers the order in which keys were added.
type Map[K comparable, V any] struct {
	spots map[K]int
	items []entry[K, V]
}

type entry[K comparable, V any] struct {
	key   K
	value V
	alive bool
}

func NewMap[K comparable, V any]() *Map[K, V] { return &Map[K, V]{spots: map[K]int{}} }

// With adds a pair and returns the map, for {"a": 1, "b": 2}.
func (m *Map[K, V]) With(k K, v V) *Map[K, V] { m.Put(k, v); return m }

func (m *Map[K, V]) Len() int64 { return int64(len(m.spots)) }

func (m *Map[K, V]) Has(k K) bool { _, ok := m.spots[k]; return ok }

func (m *Map[K, V]) Get(k K) V {
	i, ok := m.spots[k]
	if !ok {
		Fail("no-key", ShowIn(k))
	}
	return m.items[i].value
}

func (m *Map[K, V]) GetOr(k K, fallback V) V {
	if i, ok := m.spots[k]; ok {
		return m.items[i].value
	}
	return fallback
}

func (m *Map[K, V]) Put(k K, v V) {
	if i, ok := m.spots[k]; ok {
		m.items[i].value = v
		return
	}
	m.spots[k] = len(m.items)
	m.items = append(m.items, entry[K, V]{k, v, true})
}

func RemoveKey[K comparable, V any](m *Map[K, V], k K) {
	i, ok := m.spots[k]
	if !ok {
		Fail("no-key", ShowIn(k))
	}
	delete(m.spots, k)
	m.items[i] = entry[K, V]{}
	if len(m.items) > 32 && len(m.spots) < len(m.items)/2 {
		kept := make([]entry[K, V], 0, len(m.spots))
		for _, e := range m.items {
			if e.alive {
				m.spots[e.key] = len(kept)
				kept = append(kept, e)
			}
		}
		m.items = kept
	}
}

func Keys[K comparable, V any](m *Map[K, V]) *List[K] {
	r := make([]K, 0, len(m.spots))
	for _, e := range m.items {
		if e.alive {
			r = append(r, e.key)
		}
	}
	return &List[K]{r}
}

func Values[K comparable, V any](m *Map[K, V]) *List[V] {
	r := make([]V, 0, len(m.spots))
	for _, e := range m.items {
		if e.alive {
			r = append(r, e.value)
		}
	}
	return &List[V]{r}
}

// The interfaces below let one function handle every list, map and record.
type container interface {
	show() string
	same(any) bool
	clone(seen map[any]any) any
	json(*strings.Builder)
}

// Record is implemented by the structs the compiler writes for {name: "Ada"}.
type Record interface {
	Fields() ([]string, []any)
	CloneIn(seen map[any]any) any
}

// open_records are the records being shown right now. A record can lead back to itself.
var open_records = map[Record]bool{}

func enter_record(r Record) bool {
	if open_records[r] {
		return false
	}
	open_records[r] = true
	return true
}

func Show(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return FloatText(x)
	case bool:
		return strconv.FormatBool(x)
	case container:
		return x.show()
	case interface{ GeerText() string }: // connections and the like
		return x.GeerText()
	case Record:
		if !enter_record(x) {
			return "{...}"
		}
		defer delete(open_records, x)
		names, values := x.Fields()
		var b strings.Builder
		b.WriteByte('{')
		for i, name := range names {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(name + ": " + ShowIn(values[i]))
		}
		b.WriteByte('}')
		return b.String()
	}
	if go_values.text != nil {
		return go_values.text(v)
	}
	return "?"
}

// ShowIn is Show for values inside something else, so text gets its quotes.
func ShowIn(v any) string {
	if m, ok := v.(hollow); ok {
		inner, has := m.open()
		if !has {
			return "none"
		}
		return ShowIn(inner)
	}
	if s, ok := v.(string); ok {
		return `"` + strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\t", "\\t").Replace(s) + `"`
	}
	return Show(v)
}

var eq_depth int

func Eq(a, b any) bool {
	switch x := a.(type) {
	case container:
		return x.same(b)
	case Record:
		y, ok := b.(Record)
		if !ok {
			return false
		}
		if a == b {
			return true
		}
		eq_depth++
		if eq_depth > 500_000 {
			eq_depth = 0
			Fail("circle")
		}
		_, xs := x.Fields()
		_, ys := y.Fields()
		for i := range xs {
			if !Eq(xs[i], ys[i]) {
				eq_depth--
				return false
			}
		}
		eq_depth--
		return true
	case string, int64, float64, bool, Bytes:
		return a == b
	}
	if go_values.same != nil {
		return go_values.same(a, b)
	}
	return a == b
}

// Copy copies everything inside too. Records that lead back to themselves stay that way.
func Copy[T any](v T) T { return CopyIn(v, map[any]any{}) }

func CopyIn[T any](v T, seen map[any]any) T {
	switch x := any(v).(type) {
	case container:
		return x.clone(seen).(T)
	case Record:
		if done, ok := seen[x]; ok {
			return done.(T)
		}
		return x.CloneIn(seen).(T)
	}
	return v
}

func (l *List[T]) show() string {
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range l.V {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(ShowIn(v))
	}
	b.WriteByte(']')
	return b.String()
}

func (l *List[T]) same(other any) bool {
	o, ok := other.(*List[T])
	if !ok || len(l.V) != len(o.V) {
		return false
	}
	for i := range l.V {
		if !Eq(l.V[i], o.V[i]) {
			return false
		}
	}
	return true
}

func (l *List[T]) clone(seen map[any]any) any {
	r := make([]T, len(l.V))
	for i, v := range l.V {
		r[i] = CopyIn(v, seen)
	}
	return &List[T]{r}
}

func (l *List[T]) json(b *strings.Builder) {
	b.WriteByte('[')
	for i, v := range l.V {
		if i > 0 {
			b.WriteString(", ")
		}
		write_json(b, v)
	}
	b.WriteByte(']')
}

func (m *Map[K, V]) each(f func(first bool, k K, v V)) {
	first := true
	for _, e := range m.items {
		if e.alive {
			f(first, e.key, e.value)
			first = false
		}
	}
}

func (m *Map[K, V]) show() string {
	var b strings.Builder
	b.WriteByte('{')
	m.each(func(first bool, k K, v V) {
		if !first {
			b.WriteString(", ")
		}
		b.WriteString(ShowIn(k) + ": " + ShowIn(v))
	})
	b.WriteByte('}')
	return b.String()
}

func (m *Map[K, V]) same(other any) bool {
	o, ok := other.(*Map[K, V])
	if !ok || len(m.spots) != len(o.spots) {
		return false
	}
	for k, i := range m.spots {
		j, ok := o.spots[k]
		if !ok || !Eq(m.items[i].value, o.items[j].value) {
			return false
		}
	}
	return true
}

func (m *Map[K, V]) clone(seen map[any]any) any {
	r := NewMap[K, V]()
	m.each(func(_ bool, k K, v V) { r.Put(k, CopyIn(v, seen)) })
	return r
}

func (m *Map[K, V]) json(b *strings.Builder) {
	b.WriteByte('{')
	m.each(func(first bool, k K, v V) {
		if !first {
			b.WriteString(", ")
		}
		b.WriteString(json_text(Show(k)) + ": ")
		write_json(b, v)
	})
	b.WriteByte('}')
}

// Unique keeps the first of every group of equal items.
func Unique[T any](l *List[T]) *List[T] {
	seen := map[any]bool{}
	r := &List[T]{[]T{}}
	for _, v := range l.V {
		switch any(v).(type) {
		case string, int64, float64, bool, Bytes:
			if seen[v] {
				continue
			}
			seen[v] = true
		default:
			if Contains(r, v) {
				continue
			}
		}
		r.V = append(r.V, v)
	}
	return r
}
