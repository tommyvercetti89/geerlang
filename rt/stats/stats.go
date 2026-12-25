// Package stats is Geer's stats module.
package stats

import (
	"math"
	"sort"

	"geer/rt"
)

func numbers[T rt.Number](l *rt.List[T], least int, name string) []float64 {
	if len(l.V) < least {
		rt.Fail("stats-few", "stats."+name, least, len(l.V))
	}
	r := make([]float64, len(l.V))
	for i, v := range l.V {
		r[i] = float64(v)
	}
	return r
}

func mean(xs []float64) float64 {
	m := 0.0
	for i, x := range xs { // step by step, so that big numbers don't run out of room
		m += (x - m) / float64(i+1)
	}
	return m
}

func Mean[T rt.Number](l *rt.List[T]) float64 { return mean(numbers(l, 1, "mean")) }

func Median[T rt.Number](l *rt.List[T]) float64 { return between(numbers(l, 1, "median"), 50) }

// Variance is the one of a sample: it divides by n - 1, like Python's statistics module.
func Variance[T rt.Number](l *rt.List[T]) float64 { return variance(numbers(l, 2, "variance")) }

func variance(xs []float64) float64 {
	m, sum := mean(xs), 0.0
	for _, x := range xs {
		sum += (x - m) * (x - m)
	}
	return sum / float64(len(xs)-1)
}

func Deviation[T rt.Number](l *rt.List[T]) float64 {
	return math.Sqrt(variance(numbers(l, 2, "deviation")))
}

// Percentile takes a value between two neighbours when the place falls between them.
func Percentile[T rt.Number](l *rt.List[T], p float64) float64 {
	if !(p >= 0 && p <= 100) {
		rt.Fail("stats-percent", rt.FloatText(p))
	}
	return between(numbers(l, 1, "percentile"), p)
}

func between(xs []float64, p float64) float64 {
	sort.Float64s(xs)
	at := p / 100 * float64(len(xs)-1)
	low := int(at)
	if low == len(xs)-1 {
		return xs[low]
	}
	return xs[low] + (at-float64(low))*(xs[low+1]-xs[low])
}

// Correlation goes from -1 to 1.
func Correlation[A, B rt.Number](a *rt.List[A], b *rt.List[B]) float64 {
	xs, ys := numbers(a, 2, "correlation"), numbers(b, 2, "correlation")
	if len(xs) != len(ys) {
		rt.Fail("stats-pairs", len(xs), len(ys))
	}
	mx, my := mean(xs), mean(ys)
	var both, x2, y2 float64
	for i := range xs {
		dx, dy := xs[i]-mx, ys[i]-my
		both += dx * dy
		x2 += dx * dx
		y2 += dy * dy
	}
	if x2 == 0 || y2 == 0 {
		rt.Fail("stats-flat")
	}
	return max(-1, min(1, both/math.Sqrt(x2)/math.Sqrt(y2)))
}

// Count says how often each item appears, the most common one first.
func Count[K comparable](l *rt.List[K]) *rt.Map[K, int64] {
	found := rt.NewMap[K, int64]()
	for _, v := range l.V {
		found.Put(v, found.GetOr(v, 0)+1)
	}
	keys := rt.Keys(found).V
	sort.SliceStable(keys, func(i, j int) bool { return found.Get(keys[i]) > found.Get(keys[j]) })
	out := rt.NewMap[K, int64]()
	for _, k := range keys {
		out.Put(k, found.Get(k))
	}
	return out
}
