// Package system is Geer's system module.
package system

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"geer/rt"
)

func Args() *rt.List[string] { return &rt.List[string]{V: append([]string{}, os.Args[1:]...)} }

func Env(name string) string { return os.Getenv(name) }

func Os() string {
	if runtime.GOOS == "darwin" {
		return "mac"
	}
	return runtime.GOOS
}

func Cores() int64 { return int64(runtime.NumCPU()) }

func Folder() string { d, _ := os.Getwd(); return d }

func Home() string { d, _ := os.UserHomeDir(); return d }

// Run starts a program directly, without a shell, so its arguments can't turn into commands.
func Run(program string, args *rt.List[string]) string {
	rt.Flush()
	var b []byte
	var err error
	list := append([]string{}, args.V...)
	rt.Wait(func() { b, err = exec.Command(program, list...).CombinedOutput() })
	if err != nil {
		reason := strings.TrimSpace(string(b))
		if reason == "" {
			reason = err.Error()
		}
		rt.Fail("run-failed", program, reason)
	}
	return string(b)
}
