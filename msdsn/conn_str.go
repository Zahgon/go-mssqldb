package msdsn

import (
	"crypto/tls"
	"errors"
	"net/url"
	"time"
)

type (
	Encryption int
	Log        uint64
)

const (
	EncryptionOff      = 0
	EncryptionRequired = 1
	EncryptionDisabled = 3
)

const (
	LogErrors      Log = 1
	LogMessages    Log = 2
	LogRows        Log = 4
	LogSQL         Log = 8
	LogParams      Log = 16
	LogTransaction Log = 32
	LogDebug       Log = 64
	LogRetries     Log = 128
)

type Config struct {
	Port       uint64
	Host       string
	Instance   string
	Database   string
	User       string
	Password   string
	Encryption Encryption
	TLSConfig  *tls.Config

	FailOverPartner string
	FailOverPort    uint64

	// If true the TLSConfig servername should use the routed server.
	HostInCertificateProvided bool

	// Read Only intent for application database.
	// NOTE: This does not make queries to most databases read-only.
	ReadOnlyIntent bool

	LogFlags Log

	ServerSPN   string
	Workstation string
	AppName     string

	// If true disables database/sql's automatic retry of queries
	// that start on bad connections.
	DisableRetry bool

	// Do not use the following.

	DialTimeout time.Duration // DialTimeout defaults to 15s. Set negative to disable.
	ConnTimeout time.Duration // Use context for timeouts.
	KeepAlive   time.Duration // Leave at default.
	PacketSize  uint16
}

func SetupTLS(certificate string, insecureSkipVerify bool, hostInCertificate string) (*tls.Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// fix for https://github.com/denisenkom/go-mssqldb/issues/166
// Go implementation of TLS payload size heuristic algorithm splits single TDS package to multiple TCP segments,
// while SQL Server seems to expect one TCP segment per encrypted TDS package.
// Setting DynamicRecordSizingDisabled to true disables that algorithm and uses 16384 bytes per TLS package

var skipSetup = errors.New("skip setting up TLS")

func Parse(dsn string) (Config, map[string]string, error) {
	_ = "STUB: not implemented"
	return *new(Config), nil, nil
}

// https://docs.microsoft.com/en-us/sql/database-engine/configure-windows/configure-the-network-packet-size-server-configuration-option\

// Ensure packet size falls within the TDS protocol range of 512 to 32767 bytes
// NOTE: Encrypted connections have a maximum size of 16383 bytes.  If you request
// a higher packet size, the server will respond with an ENVCHANGE request to
// alter the packet size to 16383 bytes.

// https://msdn.microsoft.com/en-us/library/dd341108.aspx
//
// Do not set a connection timeout. Use Context to manage such things.
// Default to zero, but still allow it to be set.

// default keep alive should be 30 seconds according to spec:
// https://msdn.microsoft.com/en-us/library/dd341108.aspx

// convert connectionParams to url style connection string
// used mostly for testing
func (p Config) URL() *url.URL { _ = "STUB: not implemented"; return nil }

var adoSynonyms = map[string]string{
	"application name": "app name",
	"data source":      "server",
	"address":          "server",
	"network address":  "server",
	"addr":             "server",
	"user":             "user id",
	"uid":              "user id",
	"initial catalog":  "database",
}

func splitConnectionString(dsn string) (res map[string]string) {
	_ = "STUB: not implemented"
	return nil
}

// "server" in ADO can include a protocol and a port.
// We only support tcp protocol

// Splits a URL of the form sqlserver://username:password@host/instance?param1=value&param2=value
func splitConnectionStringURL(dsn string) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Splits a URL in the ODBC format
func splitConnectionStringOdbc(dsn string) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Before the start of a key

// Inside a key

// Beginning of a value. May be bare or braced

// Inside a bare value

// Inside a braced value

// A closing brace inside a braced value.
// May be the end of the value or an escaped closing brace, depending on the next character

// After a value. Next character should be a semicolon or whitespace.

// Key without value

// Empty value

// Ignore whitespace

// Escaped closing brace

// End of braced value

// This character is the first character past the end,
// so it needs to be parsed like the parserStateEndValue state.

// Ignore whitespace

// Ignore whitespace

// Okay
// Unfinished key. Treat as key without value.

// Empty value

// End of braced value

// Okay

// Normalizes the given string as an ODBC-format key
func normalizeOdbcKey(s string) string { _ = "STUB: not implemented"; return "" }

func generateSpn(host string, port uint64) string { _ = "STUB: not implemented"; return "" }
