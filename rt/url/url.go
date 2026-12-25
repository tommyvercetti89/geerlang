// Package url is Geer's url module: web addresses and their parts.
package url

import (
	"net/url"
	"strings"

	"geer/rt"
)

// Encode makes a text safe anywhere in an address, like encodeURIComponent of browsers.
func Encode(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }

func Decode(s string) string {
	text, err := url.PathUnescape(s)
	if err != nil {
		rt.Fail("bad-decode", "URL")
	}
	return text
}

// read takes example.com/a as https://example.com/a, like the web module does.
func read(address string) *url.URL {
	full := strings.TrimSpace(address)
	if !strings.Contains(full, "://") {
		full = "https://" + full
	}
	u, err := url.Parse(full)
	if err != nil || u.Host == "" && u.Scheme != "file" {
		rt.Fail("bad-url", rt.ShowIn(address))
	}
	return u
}

// Parse always gives the same names. A part that isn't there is an empty text.
func Parse(address string) *rt.Map[string, string] {
	u := read(address)
	return rt.NewMap[string, string]().With("scheme", u.Scheme).With("user", u.User.Username()).With("host", u.Hostname()).
		With("port", u.Port()).With("path", u.Path).With("query", u.RawQuery).With("fragment", u.Fragment)
}

// Query reads the part behind the ? of an address. Of several values with one name the first counts.
func Query(address string) *rt.Map[string, string] {
	text := address
	if at := strings.Index(text, "?"); at >= 0 {
		text = text[at+1:]
	}
	text, _, _ = strings.Cut(text, "#")
	m := rt.NewMap[string, string]()
	for _, pair := range strings.Split(text, "&") {
		name, value, has := strings.Cut(pair, "=")
		if name == "" || !has && text == address {
			continue
		}
		a, err := url.QueryUnescape(name)
		b, err2 := url.QueryUnescape(value)
		if err != nil || err2 != nil {
			rt.Fail("bad-decode", "URL")
		}
		if !m.Has(a) {
			m.Put(a, b)
		}
	}
	return m
}

// Build adds values to an address, in the order of the map.
func Build[V any](address string, values *rt.Map[string, V]) string {
	u := read(address)
	parts := []string{}
	if u.RawQuery != "" {
		parts = append(parts, u.RawQuery)
	}
	for _, k := range rt.Keys(values).V {
		parts = append(parts, Encode(k)+"="+Encode(rt.Show(values.Get(k))))
	}
	u.RawQuery = strings.Join(parts, "&")
	return u.String()
}

// Join follows a link the way a browser does.
func Join(address, link string) string {
	to, err := url.Parse(strings.TrimSpace(link))
	if err != nil {
		rt.Fail("bad-url", rt.ShowIn(link))
	}
	return read(address).ResolveReference(to).String()
}
