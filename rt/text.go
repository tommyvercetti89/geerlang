package rt

import (
	"strings"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

// growing holds the memory behind texts that get longer step by step.
var (
	growing      [4][]byte
	next_growing int
)

// Extend is s + more for a text that grows in a loop. It writes behind the end of s when
// the room there is still free. A text never changes: whoever holds the shorter one sees
// only its own part, and a second text that starts the same gets memory of its own.
func Extend[T ~string](s, more T) T {
	if len(s) < 100 || more == "" {
		return s + more
	}
	at := unsafe.StringData(string(s))
	for i, b := range growing {
		if len(b) == len(s) && unsafe.SliceData(b) == at {
			b = append(b, more...)
			growing[i] = b
			return T(unsafe.String(unsafe.SliceData(b), len(b)))
		}
	}
	b := make([]byte, 0, 2*(len(s)+len(more)))
	b = append(append(b, s...), more...)
	growing[next_growing] = b
	next_growing = (next_growing + 1) % len(growing)
	return T(unsafe.String(unsafe.SliceData(b), len(b)))
}

func TextLen(s string) int64 { return int64(utf8.RuneCountInString(s)) }

func ascii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// TextAt counts characters, not bytes, so "şeker"[0] is "ş".
func TextAt(s string, i int64) string {
	if i >= 0 && i < int64(len(s)) && ascii(s[:i+1]) {
		return s[i : i+1]
	}
	runes := []rune(s)
	n := int64(len(runes))
	at := i
	if at < 0 {
		at += n
	}
	if at < 0 || at >= n {
		Fail("text-index", n, i)
	}
	return string(runes[at])
}

func TextSlice(s string, a, b int64) string {
	runes := []rune(s)
	from, to := bounds(int64(len(runes)), a, b)
	return string(runes[from:to])
}

func TextFind(s, part string) int64 {
	i := strings.Index(s, part)
	if i < 0 {
		return -1
	}
	return TextLen(s[:i])
}

func RepeatText[T ~string](s T, n int64) T {
	if n <= 0 {
		return ""
	}
	return T(strings.Repeat(string(s), int(n)))
}

func Split(s, by string) *List[string] { return &List[string]{strings.Split(s, by)} }
func Words(s string) *List[string]     { return &List[string]{strings.Fields(s)} }

func Lines(s string) *List[string] {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return &List[string]{[]string{}}
	}
	return &List[string]{strings.Split(s, "\n")}
}

func Chars(s string) *List[string] {
	r := make([]string, 0, len(s))
	for _, c := range s {
		r = append(r, string(c))
	}
	return &List[string]{r}
}

func ReverseText(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func Join[T any](l *List[T], by string) string {
	parts := make([]string, len(l.V))
	for i, v := range l.V {
		parts[i] = Show(v)
	}
	return strings.Join(parts, by)
}

func Title(s string) string {
	start := true
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			start = true
			return r
		}
		if start {
			start = false
			return unicode.ToUpper(r)
		}
		return r
	}, s)
}

func PadLeft(s string, n int64) string  { return RepeatText(" ", n-TextLen(s)) + s }
func PadRight(s string, n int64) string { return s + RepeatText(" ", n-TextLen(s)) }

func Code(s string) int64 {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		Fail("text-index", 0, 0)
	}
	return int64(r)
}

func Char(n int64) string { return string(rune(n)) }

func all(s string, f func(rune) bool) bool {
	for _, r := range s {
		if !f(r) {
			return false
		}
	}
	return s != ""
}

func IsDigits(s string) bool  { return all(s, unicode.IsDigit) }
func IsLetters(s string) bool { return all(s, unicode.IsLetter) }

func Upper(s string) string              { return strings.ToUpper(s) }
func Lower(s string) string              { return strings.ToLower(s) }
func Trim(s string) string               { return strings.TrimSpace(s) }
func Replace(s, old, with string) string { return strings.ReplaceAll(s, old, with) }
func StartsWith(s, part string) bool     { return strings.HasPrefix(s, part) }
func EndsWith(s, part string) bool       { return strings.HasSuffix(s, part) }
func ContainsText(s, part string) bool   { return strings.Contains(s, part) }
func CountText(s, part string) int64     { return int64(strings.Count(s, part)) }

// WrapText breaks lines between words, so that none is longer than width. A word that is
// longer on its own stays whole.
func WrapText(s string, width int64) string {
	if width < 1 {
		Fail("text-width", width)
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		var b strings.Builder
		used := int64(0)
		for _, word := range strings.Fields(line) {
			n := TextLen(word)
			switch {
			case used == 0:
			case used+1+n > width:
				b.WriteByte('\n')
				used = 0
			default:
				b.WriteByte(' ')
				used++
			}
			b.WriteString(word)
			used += n
		}
		lines[i] = b.String()
	}
	return strings.Join(lines, "\n")
}

// Table puts rows under each other, every column as wide as its longest cell.
func Table[T any](rows *List[*List[T]]) string {
	widths := []int64{}
	cells := make([][]string, len(rows.V))
	for i, row := range rows.V {
		for j, v := range row.V {
			text := Show(v)
			cells[i] = append(cells[i], text)
			if j == len(widths) {
				widths = append(widths, 0)
			}
			widths[j] = max(widths[j], TextLen(text))
		}
	}
	lines := make([]string, len(cells))
	for i, row := range cells {
		for j, text := range row {
			if j < len(row)-1 {
				text = PadRight(text, widths[j]+2)
			}
			lines[i] += text
		}
	}
	return strings.Join(lines, "\n")
}
