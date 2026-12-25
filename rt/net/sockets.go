package net

import (
	"bufio"
	"errors"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"geer/rt"
)

const (
	connect_wait = 10 * time.Second
	read_wait    = 30.0
	longest_line = 1_000_000
)

// Socket is one TCP connection.
type Socket struct {
	conn  net.Conn
	in    *bufio.Reader
	wait  float64
	where string
	done  bool
}

func spot(host string, port int64) string {
	check(port)
	return net.JoinHostPort(host, strconv.FormatInt(port, 10))
}

func Connect(host string, port int64) *Socket {
	where := spot(host, port)
	rt.Flush()
	var conn net.Conn
	var err error
	rt.Wait(func() { conn, err = net.DialTimeout("tcp", where, connect_wait) })
	ConnectFailed(where, host, err)
	return Wrap(conn)
}

func Wrap(conn net.Conn) *Socket {
	return &Socket{conn: conn, in: bufio.NewReaderSize(conn, 64*1024), wait: read_wait, where: conn.RemoteAddr().String()}
}

// ConnectFailed turns an error into a message. No error, no message.
func ConnectFailed(where, host string, err error) {
	if err == nil {
		return
	}
	var lookup *net.DNSError
	var slow net.Error
	switch {
	case errors.As(err, &lookup):
		rt.Fail("net-lookup", rt.ShowIn(host))
	case refused(err):
		rt.Fail("net-refused", where)
	case errors.As(err, &slow) && slow.Timeout():
		rt.Fail("net-silent", where)
	}
	rt.Fail("net-connect", where, reason(err))
}

// Windows has its own numbers for network errors, and its texts come in the user's
// language. So only the number is safe to look at. No other system uses these numbers.
const (
	win_denied  = syscall.Errno(10013)
	win_in_use  = syscall.Errno(10048)
	win_aborted = syscall.Errno(10053)
	win_reset   = syscall.Errno(10054)
	win_refused = syscall.Errno(10061)
)

func is_any(err error, kinds ...error) bool {
	for _, k := range kinds {
		if errors.Is(err, k) {
			return true
		}
	}
	return false
}

func refused(err error) bool { return is_any(err, syscall.ECONNREFUSED, win_refused) }

// reason is the last and most useful part of a Go error.
func reason(err error) string {
	parts := strings.Split(err.Error(), ": ")
	return parts[len(parts)-1]
}

func trouble(err error, wait float64) {
	var slow net.Error
	switch {
	case is_any(err, io.EOF, io.ErrUnexpectedEOF, syscall.ECONNRESET, syscall.EPIPE, win_reset, win_aborted):
		rt.Fail("net-closed")
	case errors.Is(err, net.ErrClosed):
		rt.Fail("net-done")
	case errors.As(err, &slow) && slow.Timeout():
		rt.Fail("net-timeout", rt.FloatText(wait))
	}
	rt.Fail("net-other", reason(err))
}

func deadline(wait float64) time.Time {
	if wait <= 0 {
		return time.Time{}
	}
	return time.Now().Add(time.Duration(wait * float64(time.Second)))
}

func (s *Socket) ready() {
	if s.done {
		rt.Fail("net-done")
	}
	rt.Flush()
	s.conn.SetDeadline(deadline(s.wait))
}

func (s *Socket) Send(data string) {
	s.ready()
	var err error
	rt.Wait(func() { _, err = io.WriteString(s.conn, data) })
	if err != nil {
		trouble(err, s.wait)
	}
}

// Read waits for the next piece of data. Empty bytes mean the other side is finished.
func (s *Socket) Read() rt.Bytes {
	s.ready()
	b := make([]byte, 64*1024)
	var n int
	var err error
	rt.Wait(func() { n, err = s.in.Read(b) })
	if err != nil && err != io.EOF && n == 0 {
		trouble(err, s.wait)
	}
	return rt.Bytes(b[:n])
}

func (s *Socket) ReadExactly(count int64) rt.Bytes {
	if count < 0 {
		rt.Fail("negative", count)
	}
	s.ready()
	var b strings.Builder // grows with what arrives, so a huge count costs nothing up front
	var err error
	rt.Wait(func() { _, err = io.CopyN(&b, s.in, count) })
	if err != nil {
		trouble(err, s.wait)
	}
	return rt.Bytes(b.String())
}

func (s *Socket) ReadLine() string {
	s.ready()
	var line []byte
	for {
		var err error
		rt.Wait(func() {
			var part []byte
			part, err = s.in.ReadSlice('\n')
			line = append(line, part...)
		})
		if len(line) > longest_line {
			rt.Fail("net-long")
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF && len(line) > 0 {
			break
		}
		if err != nil {
			trouble(err, s.wait)
		}
		break
	}
	return strings.TrimRight(string(line), "\r\n")
}

func (s *Socket) ReadAll() rt.Bytes {
	s.ready()
	var b []byte
	var err error
	rt.Wait(func() { b, err = io.ReadAll(s.in) })
	if err != nil {
		trouble(err, s.wait)
	}
	return rt.Bytes(b)
}

func (s *Socket) Timeout(seconds float64) { s.wait = seconds }
func (s *Socket) Address() string         { return s.where }
func (s *Socket) GeerText() string        { return "connection to " + s.where }

func (s *Socket) Close() {
	s.done = true
	s.conn.Close()
}

// Server waits for TCP connections.
type Server struct {
	in   *net.TCPListener
	wait float64
}

func listen_spot(host string, port int64) string {
	if port == 0 { // any free port
		return net.JoinHostPort(host, "0")
	}
	return spot(host, port)
}

func listen_failed(port int64, err error) {
	switch {
	case err == nil:
		return
	case is_any(err, syscall.EADDRINUSE, win_in_use):
		rt.Fail("net-busy", port)
	case is_any(err, os.ErrPermission, win_denied):
		rt.Fail("net-denied", port)
	}
	rt.Fail("net-listen", port, reason(err))
}

// Listener opens a port, or stops with a message that says why it can't.
func Listener(host string, port int64) *net.TCPListener {
	in, err := net.Listen("tcp", listen_spot(host, port))
	listen_failed(port, err)
	return in.(*net.TCPListener)
}

func Listen(host string, port int64) *Server { return &Server{in: Listener(host, port)} }

func (s *Server) Accept() *Socket {
	rt.Flush()
	s.in.SetDeadline(deadline(s.wait))
	var conn net.Conn
	var err error
	rt.Wait(func() { conn, err = s.in.Accept() })
	if err != nil {
		trouble(err, s.wait)
	}
	return Wrap(conn)
}

// Serve answers every visitor in a task of its own, until the server is closed.
// A visitor whose task fails is reported and does not disturb the others.
func (s *Server) Serve(visit func(*Socket)) {
	rt.Flush()
	rt.Begin()
	seats := make(chan bool, 1000)
	rt.Wait(func() {
		s.in.SetDeadline(time.Time{})
		for {
			seats <- true
			conn, err := s.in.Accept()
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if err != nil { // out of open files, for one: give it a moment
				<-seats
				time.Sleep(50 * time.Millisecond)
				continue
			}
			go func() {
				defer func() { conn.Close(); <-seats }()
				if e := rt.RunTask(func() { visit(Wrap(conn)); rt.Flush() }); e != nil {
					rt.Report(e)
				}
			}()
		}
	})
}

func (s *Server) Port() int64             { return int64(s.in.Addr().(*net.TCPAddr).Port) }
func (s *Server) Timeout(seconds float64) { s.wait = seconds }
func (s *Server) Close()                  { s.in.Close() }
func (s *Server) GeerText() string        { return "server on " + s.in.Addr().String() }

// Udp sends and receives single packets.
type Udp struct {
	conn *net.UDPConn
	wait float64
	from *net.UDPAddr
}

func OpenUdp(host string, port int64) *Udp {
	addr, err := net.ResolveUDPAddr("udp", listen_spot(host, port))
	if err == nil {
		var conn *net.UDPConn
		if conn, err = net.ListenUDP("udp", addr); err == nil {
			u := &Udp{conn: conn}
			if host == "" { // a client, so an answer that got lost should not hang it
				u.wait = read_wait
			}
			return u
		}
	}
	listen_failed(port, err)
	return nil
}

func (u *Udp) Send(host string, port int64, data string) {
	rt.Flush()
	where := spot(host, port)
	var to *net.UDPAddr
	var err error
	rt.Wait(func() { to, err = net.ResolveUDPAddr("udp", where) })
	ConnectFailed(host, host, err)
	if _, err := u.conn.WriteToUDP([]byte(data), to); err != nil {
		trouble(err, u.wait)
	}
}

func (u *Udp) Reply(data string) {
	if u.from == nil {
		rt.Fail("net-nobody")
	}
	if _, err := u.conn.WriteToUDP([]byte(data), u.from); err != nil {
		trouble(err, u.wait)
	}
}

func (u *Udp) Read() rt.Bytes {
	rt.Flush()
	b := make([]byte, 64*1024)
	u.conn.SetReadDeadline(deadline(u.wait))
	var n int
	var from *net.UDPAddr
	var err error
	rt.Wait(func() { n, from, err = u.conn.ReadFromUDP(b) })
	if err != nil {
		trouble(err, u.wait)
	}
	u.from = from
	return rt.Bytes(b[:n])
}

func (u *Udp) Sender() string {
	if u.from == nil {
		rt.Fail("net-nobody")
	}
	return u.from.IP.String()
}

func (u *Udp) SenderPort() int64 {
	if u.from == nil {
		rt.Fail("net-nobody")
	}
	return int64(u.from.Port)
}

func (u *Udp) Port() int64             { return int64(u.conn.LocalAddr().(*net.UDPAddr).Port) }
func (u *Udp) Timeout(seconds float64) { u.wait = seconds }
func (u *Udp) Close()                  { u.conn.Close() }
func (u *Udp) GeerText() string        { return "udp on " + u.conn.LocalAddr().String() }
