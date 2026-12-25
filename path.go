package main

import (
	"os"
	"path/filepath"
	"strings"
)

// edit_path works on the text of a Windows PATH: it drops every mention of dir and,
// when add is true, puts dir in front. The other folders stay exactly as they were.
func edit_path(path, dir string, add bool) string {
	clean := func(s string) string {
		s = strings.Trim(strings.TrimSpace(s), `"`)
		return strings.ToLower(strings.TrimRight(windows_names(s), `\/`))
	}
	var keep []string
	if add {
		keep = append(keep, dir)
	}
	found := false
	for _, part := range strings.Split(path, ";") {
		if clean(part) == clean(dir) {
			found = true
		} else if part != "" {
			keep = append(keep, part)
		}
	}
	if !found && !add {
		return path
	}
	return strings.Join(keep, ";")
}

// windows_names fills in %NAMES% from the environment. Unknown ones stay as they are.
func windows_names(s string) string {
	parts := strings.Split(s, "%")
	var b strings.Builder
	b.WriteString(parts[0])
	for i := 1; i < len(parts); i++ {
		if value := os.Getenv(parts[i]); value != "" && i+1 < len(parts) {
			b.WriteString(value + parts[i+1])
			i++
			continue
		}
		b.WriteString("%" + parts[i])
	}
	return filepath.FromSlash(b.String())
}
