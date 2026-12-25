package rt

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Bytes is raw data. It is built on string, so it never changes and works as a map key.
type Bytes string

func BytesOf(l *List[int64]) Bytes {
	b := make([]byte, len(l.V))
	for i, n := range l.V {
		if n < 0 || n > 255 {
			Fail("byte-range", n)
		}
		b[i] = byte(n)
	}
	return Bytes(b)
}

func BytesText(b Bytes) string {
	if !utf8.ValidString(string(b)) {
		Fail("not-text")
	}
	return string(b)
}

func BytesList(b Bytes) *List[int64] {
	r := make([]int64, len(b))
	for i := range r {
		r[i] = int64(b[i])
	}
	return &List[int64]{r}
}

func BytesJoin(l *List[Bytes]) Bytes {
	var out strings.Builder
	for _, b := range l.V {
		out.WriteString(string(b))
	}
	return Bytes(out.String())
}

func ByteAt(b Bytes, i int64) int64 {
	n := int64(len(b))
	at := i
	if at < 0 {
		at += n
	}
	if at < 0 || at >= n {
		Fail("byte-index", n, i)
	}
	return int64(b[at])
}

func BytesSlice(b Bytes, from, to int64) Bytes {
	x, y := bounds(int64(len(b)), from, to)
	return b[x:y]
}

func BytesFind(b, part Bytes) int64 { return int64(strings.Index(string(b), string(part))) }
func HasByte(b Bytes, n int64) bool {
	return n >= 0 && n < 256 && strings.IndexByte(string(b), byte(n)) >= 0
}
func BytesHex(b Bytes) string    { return hex.EncodeToString([]byte(b)) }
func BytesBase64(b Bytes) string { return base64.StdEncoding.EncodeToString([]byte(b)) }

func BytesFromHex(s string) Bytes {
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		Fail("bad-decode", "hex")
	}
	return Bytes(b)
}

func BytesFromBase64(s string) Bytes {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
	if err != nil {
		Fail("bad-decode", "base64")
	}
	return Bytes(b)
}

// Pack writes a number into size bytes, the big end first or last.
func Pack(n, size int64, big bool) Bytes {
	if size < 1 || size > 8 {
		Fail("pack-size", size)
	}
	if n < 0 || size < 8 && n>>(8*uint(size)) != 0 {
		Fail("pack-fit", n, size)
	}
	b := make([]byte, size)
	for i := range b {
		at := i
		if big {
			at = len(b) - 1 - i
		}
		b[at] = byte(n >> (8 * uint(i)))
	}
	return Bytes(b)
}

func Unpack(b Bytes, big bool) int64 {
	if len(b) < 1 || len(b) > 8 {
		Fail("pack-size", len(b))
	}
	var n uint64
	for i := range []byte(b) {
		at := i
		if !big {
			at = len(b) - 1 - i
		}
		n = n<<8 | uint64(b[at])
	}
	if n > 1<<63-1 {
		overflow()
	}
	return int64(n)
}

// BytesDump shows sixteen bytes a line: place, numbers, and the readable characters.
func BytesDump(b Bytes) string {
	var out strings.Builder
	for at := 0; at < len(b); at += 16 {
		row := b[at:min(at+16, len(b))]
		shown := []byte(row)
		for i, c := range shown {
			if c < 32 || c > 126 {
				shown[i] = '.'
			}
		}
		if at > 0 {
			out.WriteByte('\n')
		}
		fmt.Fprintf(&out, "%08x  %-47s  %s", at, row.show(), shown)
	}
	return out.String()
}

func (b Bytes) show() string               { return fmt.Sprintf("% x", string(b)) }
func (b Bytes) same(other any) bool        { return any(b) == other }
func (b Bytes) clone(seen map[any]any) any { return b }
func (b Bytes) json(out *strings.Builder)  { out.WriteString(json_text(BytesHex(b))) }

func Shl(a, n int64) int64 {
	if n < 0 {
		Fail("negative", n)
	}
	if a == 0 {
		return 0
	}
	if n > 62 {
		overflow()
	}
	r := a << uint(n)
	if r>>uint(n) != a {
		overflow()
	}
	return r
}

func Shr(a, n int64) int64 {
	if n < 0 {
		Fail("negative", n)
	}
	return a >> uint(min(n, 63))
}

func ParseBase(s string, base int64) int64 {
	if base < 2 || base > 36 {
		Fail("bad-base", base)
	}
	clean := strings.ToLower(strings.TrimSpace(s))
	if base == 16 {
		clean = strings.TrimPrefix(clean, "0x")
	}
	if base == 2 {
		clean = strings.TrimPrefix(clean, "0b")
	}
	n, err := strconv.ParseInt(clean, int(base), 64)
	if err != nil {
		Fail("not-number", ShowIn(s))
	}
	return n
}

func InBase(n, base int64) string { return strconv.FormatInt(n, int(base)) }

func FileReadBytes(path string) Bytes {
	b, err := os.ReadFile(path)
	file_fail(path, err)
	return Bytes(b)
}
