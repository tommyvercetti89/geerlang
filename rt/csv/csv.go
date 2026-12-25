// Package csv is Geer's csv module: tables as text, the way spreadsheets save them.
package csv

import (
	"encoding/csv"
	"errors"
	"strings"
	"unicode/utf8"

	"geer/rt"
)

func mark(sep string) rune {
	r, size := utf8.DecodeRuneInString(sep)
	if size == 0 || size != len(sep) || r == '"' || r == '\n' || r == '\r' || r == utf8.RuneError {
		rt.Fail("csv-mark", rt.ShowIn(sep))
	}
	return r
}

// Parse gives the rows. They may have different lengths, because real files do.
func Parse(text, sep string) *rt.List[*rt.List[string]] {
	r := csv.NewReader(strings.NewReader(text))
	r.Comma, r.FieldsPerRecord = mark(sep), -1
	rows, err := r.ReadAll()
	var bad *csv.ParseError
	if errors.As(err, &bad) {
		rt.Fail("bad-csv", bad.Line, bad.Err)
	}
	return rt.FromSlice(rows, func(row []string) *rt.List[string] { return &rt.List[string]{V: row} })
}

func Read(path, sep string) *rt.List[*rt.List[string]] { return Parse(rt.FileRead(path), sep) }

// Maps takes the names of the columns from the first row.
func Maps(text, sep string) *rt.List[*rt.Map[string, string]] {
	rows := Parse(text, sep).V
	out := &rt.List[*rt.Map[string, string]]{V: []*rt.Map[string, string]{}}
	if len(rows) == 0 {
		return out
	}
	names := rows[0].V
	for i, name := range names {
		for _, other := range names[:i] {
			if name == other {
				rt.Fail("csv-twice", rt.ShowIn(name))
			}
		}
	}
	for n, row := range rows[1:] {
		if len(row.V) > len(names) {
			rt.Fail("csv-wide", n+2, len(row.V), len(names))
		}
		m := rt.NewMap[string, string]()
		for i, name := range names {
			value := ""
			if i < len(row.V) {
				value = row.V[i]
			}
			m.Put(name, value)
		}
		out.V = append(out.V, m)
	}
	return out
}

func Text[T any](rows *rt.List[*rt.List[T]], sep string) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	w.Comma = mark(sep)
	for _, row := range rows.V {
		cells := make([]string, len(row.V))
		for i, v := range row.V {
			cells[i] = rt.Show(v)
		}
		w.Write(cells) // a strings.Builder never fails
	}
	w.Flush()
	return b.String()
}

func Write[T any](path string, rows *rt.List[*rt.List[T]], sep string) {
	rt.FileWrite(path, Text(rows, sep))
}
