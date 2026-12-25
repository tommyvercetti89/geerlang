// Package secure opens encrypted connections. It stands alone because TLS is big,
// and programs that don't use it should stay small.
package secure

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	gonet "net"
	"strconv"
	"strings"
	"time"

	"geer/rt"
	"geer/rt/net"
)

func Connect(host string, port int64) *net.Socket {
	if port < 1 || port > 65535 {
		rt.Fail("bad-port", port)
	}
	where := gonet.JoinHostPort(host, strconv.FormatInt(port, 10))
	rt.Flush()
	var conn *tls.Conn
	var err error
	rt.Wait(func() {
		conn, err = tls.DialWithDialer(&gonet.Dialer{Timeout: 10 * time.Second}, "tcp", where, &tls.Config{ServerName: host})
	})
	if err != nil {
		var bad *tls.CertificateVerificationError
		var unknown x509.UnknownAuthorityError
		if errors.As(err, &bad) || errors.As(err, &unknown) {
			parts := strings.SplitN(err.Error(), "x509: ", 2)
			rt.Fail("net-trust", where, parts[len(parts)-1])
		}
		net.ConnectFailed(where, host, err)
	}
	return net.Wrap(conn)
}
