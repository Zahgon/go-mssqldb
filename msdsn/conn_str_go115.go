//go:build go1.15
// +build go1.15

package msdsn

import (
	"crypto/tls"
)

func setupTLSCommonName(config *tls.Config, pem []byte) error {
	_ = "STUB: not implemented"
	// fix for https://github.com/denisenkom/go-mssqldb/issues/704
	// A SSL/TLS certificate Common Name (CN) containing the ":" character
	// (which is a non-standard character) will cause normal verification to fail.
	// Since the VerifyConnection callback runs after normal certificate
	// verification, confirm that SetupTLS() has been called
	// with "insecureSkipVerify=false", then InsecureSkipVerify must be set to true
	// for this VerifyConnection callback to accomplish certificate verification.
	return nil
}
