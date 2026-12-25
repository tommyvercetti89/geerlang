package rt

import (
	"strings"
	"time"
)

const day_form = "2006-01-02"

func moment(seconds float64) time.Time {
	return time.UnixMilli(int64(seconds * 1000))
}

// TimeFormat fills in YYYY MM DD hh mm ss and leaves everything else as it is.
func TimeFormat(seconds float64, form string) string {
	t := moment(seconds)
	return strings.NewReplacer("YYYY", t.Format("2006"), "MM", t.Format("01"), "DD", t.Format("02"),
		"hh", t.Format("15"), "mm", t.Format("04"), "ss", t.Format("05")).Replace(form)
}

func TimeParse(s string) float64 {
	clean := strings.Replace(strings.TrimSpace(s), "T", " ", 1)
	for _, form := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04", day_form} {
		if t, err := time.ParseInLocation(form, clean, time.Local); err == nil {
			return float64(t.UnixMilli()) / 1000
		}
	}
	Fail("bad-date", ShowIn(s))
	return 0
}

func read_day(s string) time.Time {
	t, err := time.Parse(day_form, strings.TrimSpace(s))
	if err != nil {
		Fail("bad-date", ShowIn(s))
	}
	return t
}

func AddDays(day string, n int64) string {
	return read_day(day).AddDate(0, 0, int(n)).Format(day_form)
}

func DaysBetween(a, b string) int64 {
	return int64(read_day(b).Sub(read_day(a)).Hours() / 24)
}

// Weekday counts from Monday, 1 to 7.
func Weekday(day string) int64 {
	if w := read_day(day).Weekday(); w != time.Sunday {
		return int64(w)
	}
	return 7
}
