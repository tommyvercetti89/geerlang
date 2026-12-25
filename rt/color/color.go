// Package color is Geer's color module. Colors only appear where a person looks at a
// terminal that can show them. In a file, a pipe or an editor the text stays plain.
package color

import (
	"os"

	"geer/rt"
)

var known, colorful bool

func can_show() bool {
	if !known {
		known = true
		info, err := os.Stdout.Stat()
		colorful = err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && os.Getenv("GEER_EDITOR") == "" && ready()
	}
	return colorful
}

func paint(code string, v any) string {
	text := rt.Show(v)
	if !can_show() || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func Red(v any) string       { return paint("31", v) }
func Green(v any) string     { return paint("32", v) }
func Yellow(v any) string    { return paint("33", v) }
func Blue(v any) string      { return paint("34", v) }
func Magenta(v any) string   { return paint("35", v) }
func Cyan(v any) string      { return paint("36", v) }
func Gray(v any) string      { return paint("90", v) }
func Bold(v any) string      { return paint("1", v) }
func Underline(v any) string { return paint("4", v) }
