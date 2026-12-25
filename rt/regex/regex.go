// Package regex is Geer's regex module. Go's engine never backtracks, so no pattern
// can make it hang, not even with input an attacker picked.
package regex

import (
	"regexp"
	"strings"

	"geer/rt"
)

var known = map[string]*regexp.Regexp{}

func read(pattern string) *regexp.Regexp {
	if p := known[pattern]; p != nil {
		return p
	}
	p, err := regexp.Compile(pattern)
	if err != nil {
		reason := strings.TrimPrefix(err.Error(), "error parsing regexp: ")
		rt.Fail("bad-pattern", pattern, reason)
	}
	if len(known) > 500 {
		known = map[string]*regexp.Regexp{}
	}
	known[pattern] = p
	return p
}

func Test(s, pattern string) bool { return read(pattern).MatchString(s) }

func Find(s, pattern string) rt.Maybe[string] {
	at := read(pattern).FindStringIndex(s)
	if at == nil {
		return rt.Maybe[string]{}
	}
	return rt.Maybe[string]{V: s[at[0]:at[1]], Has: true}
}

func FindAll(s, pattern string) *rt.List[string] {
	return rt.NewList(read(pattern).FindAllString(s, -1)...)
}

// Groups gives what the ( ) parts matched, or none when the pattern doesn't fit.
func Groups(s, pattern string) rt.Maybe[*rt.List[string]] {
	m := read(pattern).FindStringSubmatch(s)
	if m == nil {
		return rt.Maybe[*rt.List[string]]{}
	}
	return rt.Maybe[*rt.List[string]]{V: rt.NewList(m[1:]...), Has: true}
}

func Replace(s, pattern, with string) string { return read(pattern).ReplaceAllString(s, with) }

func Split(s, pattern string) *rt.List[string] {
	return rt.NewList(read(pattern).Split(s, -1)...)
}

func Escape(s string) string { return regexp.QuoteMeta(s) }
