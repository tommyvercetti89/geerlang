package net

import (
	"io"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"

	"geer/rt"
)

// Windows numbers its network errors differently and describes them in the user's
// language. This wraps them the way Go does, so they can be checked on any system.
func TestWindowsErrors(t *testing.T) {
	wrap := func(number int) error {
		return &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connectex", syscall.Errno(number))}
	}
	message := func(f func()) (code string) {
		defer func() {
			if e, ok := recover().(*rt.Err); ok {
				code = e.Code
			}
		}()
		f()
		return ""
	}
	for _, c := range []struct {
		name, want string
		f          func()
	}{
		{"refused", "net-refused", func() { ConnectFailed("a:1", "a", wrap(10061)) }},
		{"in use", "net-busy", func() { listen_failed(80, wrap(10048)) }},
		{"denied", "net-denied", func() { listen_failed(80, wrap(10013)) }},
		{"reset", "net-closed", func() { trouble(wrap(10054), 1) }},
		{"aborted", "net-closed", func() { trouble(wrap(10053), 1) }},
		{"end", "net-closed", func() { trouble(io.EOF, 1) }},
		{"other", "net-connect", func() { ConnectFailed("a:1", "a", wrap(10099)) }},
	} {
		if got := message(c.f); got != c.want {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
	b, _ := os.ReadFile("sockets.go")
	if strings.Contains(string(b), "strings.Contains(err.Error()") {
		t.Error("sockets.go searches the text of an error, which changes with the language of the system")
	}
}
