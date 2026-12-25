// Package json is Geer's json module.
package json

import (
	"encoding/json"
	"io"
	"strings"

	"geer/rt"
)

// Parse keeps the order of keys, which plain Go maps would lose.
func Parse(s string) rt.Data {
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	v, err := value(dec)
	if err == nil {
		if _, extra := dec.Token(); extra != io.EOF {
			rt.Fail("json-parse", dec.InputOffset())
		}
		return v
	}
	rt.Fail("json-parse", dec.InputOffset())
	return v
}

func value(dec *json.Decoder) (rt.Data, error) {
	t, err := dec.Token()
	if err != nil {
		return rt.Data{}, err
	}
	switch x := t.(type) {
	case json.Delim:
		if x == '[' {
			l := rt.NewList[rt.Data]()
			for dec.More() {
				v, err := value(dec)
				if err != nil {
					return v, err
				}
				l.Append(v)
			}
			_, err := dec.Token()
			return rt.Data{V: l}, err
		}
		m := rt.NewMap[string, rt.Data]()
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return rt.Data{}, err
			}
			v, err := value(dec)
			if err != nil {
				return v, err
			}
			m.Put(k.(string), v)
		}
		_, err := dec.Token()
		return rt.Data{V: m}, err
	case json.Number:
		if n, err := x.Int64(); err == nil {
			return rt.Data{V: n}, nil
		}
		f, err := x.Float64()
		return rt.Data{V: f}, err
	}
	return rt.Data{V: t}, nil
}
