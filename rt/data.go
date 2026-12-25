package rt

import (
	"math"
	"strconv"
	"strings"
)

// Data is a value that came from JSON. Its kind is only known while running.
// V is nil, bool, int64, float64, string, *List[Data] or *Map[string, Data].
type Data struct{ V any }

func (d Data) show() string {
	if s, ok := d.V.(string); ok {
		return s
	}
	var b strings.Builder
	d.json(&b)
	return b.String()
}

func (d Data) same(other any) bool {
	o, ok := other.(Data)
	if !ok {
		return false
	}
	if x, ok := as_float(d.V); ok {
		y, ok := as_float(o.V)
		return ok && x == y
	}
	return Eq(d.V, o.V)
}

func (d Data) clone(seen map[any]any) any { return Data{CopyIn(d.V, seen)} }

func (d Data) json(b *strings.Builder) {
	if d.V == nil {
		b.WriteString("null")
		return
	}
	write_json(b, d.V)
}

func as_float(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

func (d Data) kind() string {
	names := map[string][2]string{
		"null": {"null", "null"}, "bool": {"true/false", "true/false"}, "number": {"a number", "sayı"},
		"text": {"text", "metin"}, "list": {"a list", "liste"}, "object": {"an object", "nesne"},
	}
	name := "object"
	switch d.V.(type) {
	case nil:
		name = "null"
	case bool:
		name = "bool"
	case int64, float64:
		name = "number"
	case string:
		name = "text"
	case *List[Data]:
		name = "list"
	}
	if Lang == "tr" {
		return names[name][1]
	}
	return names[name][0]
}

func (d Data) Key(k string) Data {
	m, ok := d.V.(*Map[string, Data])
	if !ok {
		Fail("json-kind", d.kind())
	}
	if !m.Has(k) {
		Fail("json-key", ShowIn(k))
	}
	return m.Get(k)
}

func (d Data) At(i int64) Data {
	l, ok := d.V.(*List[Data])
	if !ok {
		Fail("json-kind", d.kind())
	}
	return l.At(i)
}

func (d Data) Has(k string) bool {
	m, ok := d.V.(*Map[string, Data])
	return ok && m.Has(k)
}

// Items is what `for x in data` walks over: list items, or the keys of an object.
func (d Data) Items() *List[Data] {
	switch x := d.V.(type) {
	case *List[Data]:
		return x
	case *Map[string, Data]:
		return MapList(Keys(x), func(k string) Data { return Data{k} })
	}
	Fail("json-kind", d.kind())
	return nil
}

func (d Data) Keys() *List[string] {
	m, ok := d.V.(*Map[string, Data])
	if !ok {
		Fail("json-kind", d.kind())
	}
	return Keys(m)
}

func (d Data) Len() int64 {
	switch x := d.V.(type) {
	case *List[Data]:
		return int64(len(x.V))
	case *Map[string, Data]:
		return x.Len()
	case string:
		return TextLen(x)
	}
	Fail("json-kind", d.kind())
	return 0
}

func (d Data) Number() float64 {
	if f, ok := as_float(d.V); ok {
		return f
	}
	if s, ok := d.V.(string); ok {
		return ParseNumber(s)
	}
	Fail("json-kind", d.kind())
	return 0
}

func (d Data) Int() int64 {
	switch x := d.V.(type) {
	case int64:
		return x
	case float64:
		return FloatToInt(x)
	case string:
		return ParseInt(x)
	}
	Fail("json-kind", d.kind())
	return 0
}

func (d Data) Bool() bool {
	b, ok := d.V.(bool)
	if !ok {
		Fail("json-kind", d.kind())
	}
	return b
}

func json_text(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 0x20:
			hex := strconv.FormatInt(int64(r), 16)
			b.WriteString(`\u` + strings.Repeat("0", 4-len(hex)) + hex)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func write_json(b *strings.Builder, v any) {
	switch x := v.(type) {
	case string:
		b.WriteString(json_text(x))
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			b.WriteString("null")
			return
		}
		b.WriteString(FloatText(x))
	case container:
		x.json(b)
	case interface{ GeerText() string }:
		b.WriteString(json_text(x.GeerText()))
	case Record:
		if !enter_record(x) {
			Fail("circle")
		}
		defer delete(open_records, x)
		names, values := x.Fields()
		b.WriteByte('{')
		for i, name := range names {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(json_text(name) + ": ")
			write_json(b, values[i])
		}
		b.WriteByte('}')
	case int64, bool:
		b.WriteString(Show(v))
	default:
		if go_values.json == nil {
			b.WriteString(Show(v))
			return
		}
		go_values.json(b, v)
	}
}

// ToJson is json.text(value) in Geer.
func ToJson(v any) string {
	var b strings.Builder
	write_json(&b, v)
	return b.String()
}
