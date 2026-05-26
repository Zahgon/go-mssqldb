package mssql

import (
	"net"
	"time"
)

type timeoutConn struct {
	c       net.Conn
	timeout time.Duration
}

func newTimeoutConn(conn net.Conn, timeout time.Duration) *timeoutConn {
	_ = "STUB: not implemented"
	return nil
}

func (c *timeoutConn) Read(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (c *timeoutConn) Write(b []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (c timeoutConn) Close() error { _ = "STUB: not implemented"; return nil }

func (c timeoutConn) LocalAddr() net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

func (c timeoutConn) RemoteAddr() net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

func (c timeoutConn) SetDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }

func (c timeoutConn) SetReadDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }

func (c timeoutConn) SetWriteDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }

// this connection is used during TLS Handshake
// TDS protocol requires TLS handshake messages to be sent inside TDS packets
type tlsHandshakeConn struct {
	buf           *tdsBuffer
	packetPending bool
	continueRead  bool
}

func (c *tlsHandshakeConn) Read(b []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *tlsHandshakeConn) Write(b []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *tlsHandshakeConn) Close() error { _ = "STUB: not implemented"; return nil }

func (c *tlsHandshakeConn) LocalAddr() net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

func (c *tlsHandshakeConn) RemoteAddr() net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

func (c *tlsHandshakeConn) SetDeadline(_ time.Time) error { _ = "STUB: not implemented"; return nil }

func (c *tlsHandshakeConn) SetReadDeadline(_ time.Time) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *tlsHandshakeConn) SetWriteDeadline(_ time.Time) error {
	_ = "STUB: not implemented"

	// this connection just delegates all methods to it's wrapped connection
	// it also allows switching underlying connection on the fly
	// it is needed because tls.Conn does not allow switching underlying connection
	return nil
}

type passthroughConn struct {
	c net.Conn
}

func (c passthroughConn) Read(b []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c passthroughConn) Write(b []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c passthroughConn) Close() error { _ = "STUB: not implemented"; return nil }

func (c passthroughConn) LocalAddr() net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

func (c passthroughConn) RemoteAddr() net.Addr { _ = "STUB: not implemented"; return *new(net.Addr) }

func (c passthroughConn) SetDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }

func (c passthroughConn) SetReadDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }

func (c passthroughConn) SetWriteDeadline(t time.Time) error { _ = "STUB: not implemented"; return nil }
