package rt

import "strings"

// Maybe holds a value or none.
type Maybe[T any] struct {
	V   T
	Has bool
}

type hollow interface{ open() (any, bool) }

func (m Maybe[T]) open() (any, bool) { return m.V, m.Has }

// Must gives the value, or stops with a message that names the expression.
func (m Maybe[T]) Must(name string) T {
	if !m.Has {
		no_value(name)
	}
	return m.V
}

//go:noinline
func no_value(name string) {
	if name == "" {
		Fail("none-here")
	}
	Fail("none", name)
}

func (m Maybe[T]) Or(fallback T) T {
	if m.Has {
		return m.V
	}
	return fallback
}

// IsNone also takes values that can never be none, because one function in Geer
// may be used with both kinds.
func IsNone[T any](v T) bool {
	switch x := any(v).(type) {
	case hollow:
		_, has := x.open()
		return !has
	case Data:
		return x.V == nil
	}
	return false
}

func MaybeFloat(m Maybe[int64]) Maybe[float64] { return Maybe[float64]{float64(m.V), m.Has} }

func (m Maybe[T]) show() string {
	if !m.Has {
		return "none"
	}
	return Show(m.V)
}

func (m Maybe[T]) same(other any) bool {
	o, ok := other.(Maybe[T])
	return ok && m.Has == o.Has && (!m.Has || Eq(m.V, o.V))
}

func (m Maybe[T]) clone(seen map[any]any) any {
	if !m.Has {
		return m
	}
	return Maybe[T]{CopyIn(m.V, seen), true}
}

func (m Maybe[T]) json(b *strings.Builder) {
	if !m.Has {
		b.WriteString("null")
		return
	}
	write_json(b, m.V)
}

// Open looks inside a Maybe of any kind. hollow is false for every other value.
func Open(v any) (inner any, has, hollow_ bool) {
	if m, ok := v.(hollow); ok {
		inner, has = m.open()
		return inner, has, true
	}
	return v, true, false
}
