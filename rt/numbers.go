package rt

import (
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func init() { rand.Seed(time.Now().UnixNano()) }

//go:noinline
func overflow() { Fail("overflow") }

//go:noinline
func zero_divide() { Fail("zero-divide") }

func Add(a, b int64) int64 {
	c := a + b
	if (a^c)&(b^c) < 0 {
		overflow()
	}
	return c
}

func Sub(a, b int64) int64 {
	c := a - b
	if (a^b)&(a^c) < 0 {
		overflow()
	}
	return c
}

func Mul(a, b int64) int64 {
	if uint64(a+1<<31)|uint64(b+1<<31) < 1<<32 {
		return a * b
	}
	return mul_slow(a, b)
}

func mul_slow(a, b int64) int64 {
	c := a * b
	if a != 0 && (c/a != b || (a == -1 && b == math.MinInt64)) {
		overflow()
	}
	return c
}

func Neg(a int64) int64 {
	if a == math.MinInt64 {
		overflow()
	}
	return -a
}

func Div(a, b float64) float64 {
	if b == 0 {
		zero_divide()
	}
	return a / b
}

// FloorDiv and Mod round down like Python, so -7 // 2 is -4 and -7 % 2 is 1.
func FloorDiv(a, b int64) int64 {
	if b == 0 {
		zero_divide()
	}
	if b == -1 {
		return Neg(a)
	}
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func Mod(a, b int64) int64 {
	if b == 0 {
		zero_divide()
	}
	if b == -1 {
		return 0
	}
	r := a % b
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r
}

func FloorDivF(a, b float64) float64 {
	if b == 0 {
		zero_divide()
	}
	return math.Floor(a / b)
}

func ModF(a, b float64) float64 {
	if b == 0 {
		zero_divide()
	}
	r := math.Mod(a, b)
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r
}

func Pow(a, b int64) int64 {
	if b < 0 {
		Fail("negative-pow")
	}
	result := int64(1)
	for b > 0 {
		if b&1 == 1 {
			result = Mul(result, a)
		}
		b >>= 1
		if b > 0 {
			a = Mul(a, a)
		}
	}
	return result
}

func PowF(a, b float64) float64 {
	r := math.Pow(a, b)
	if math.IsNaN(r) {
		Fail("math-domain", "**", FloatText(a))
	}
	return r
}

// FloatText writes 2.5 as "2.5" and 3.0 as "3".
func FloatText(f float64) string {
	size := math.Abs(f)
	if size != 0 && (size >= 1e21 || size < 1e-6) {
		return strconv.FormatFloat(f, 'g', -1, 64)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func ParseNumber(s string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		Fail("not-number", strconv.Quote(s))
	}
	return f
}

func ParseInt(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			overflow()
		}
		Fail("not-number", strconv.Quote(s))
	}
	return n
}

func FloatToInt(f float64) int64 {
	if math.IsNaN(f) || f >= math.MaxInt64 || f <= math.MinInt64 {
		overflow()
	}
	return int64(f)
}

func Round(f float64) int64 { return FloatToInt(math.Round(f)) }

func RoundTo(f float64, places int64) float64 {
	if places < 0 || places > 15 {
		p := math.Pow(10, float64(places))
		return math.Round(f*p) / p
	}
	r, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'f', int(places), 64), 64)
	return r
}

func Fixed(f float64, places int64) string {
	if places < 0 {
		Fail("negative", places)
	}
	return strconv.FormatFloat(f, 'f', int(places), 64)
}

func AbsInt(a int64) int64 {
	if a < 0 {
		return Neg(a)
	}
	return a
}

type Number interface{ ~int64 | ~float64 }
type Ordered interface{ ~int64 | ~float64 | ~string }

func Min[T Ordered](a, b T) T {
	if b < a {
		return b
	}
	return a
}

func Max[T Ordered](a, b T) T {
	if b > a {
		return b
	}
	return a
}

func Random(a, b int64) int64 {
	if b < a {
		Fail("bad-random", a, b)
	}
	if span := b - a + 1; span > 0 {
		return a + rand.Int63n(span)
	}
	return a + int64(rand.Uint64()>>1)
}

func RandomFloat() float64 { return rand.Float64() }

func domain(name string, x, r float64) float64 {
	if math.IsNaN(r) || math.IsInf(r, 0) {
		Fail("math-domain", name, FloatText(x))
	}
	return r
}

func Sqrt(x float64) float64  { return domain("math.sqrt", x, math.Sqrt(x)) }
func Log(x float64) float64   { return domain("math.log", x, math.Log(x)) }
func Log2(x float64) float64  { return domain("math.log2", x, math.Log2(x)) }
func Log10(x float64) float64 { return domain("math.log10", x, math.Log10(x)) }
func Asin(x float64) float64  { return domain("math.asin", x, math.Asin(x)) }
func Acos(x float64) float64  { return domain("math.acos", x, math.Acos(x)) }
func Exp(x float64) float64   { return domain("math.exp", x, math.Exp(x)) }
func Floor(x float64) int64   { return FloatToInt(math.Floor(x)) }
func Ceil(x float64) int64    { return FloatToInt(math.Ceil(x)) }

func Gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return AbsInt(a)
}
