//go:build go1.10
// +build go1.10

package mssql

import (
	"database/sql/driver"
)

// NewAccessTokenConnector creates a new connector from a DSN and a token provider.
// The token provider func will be called when a new connection is requested and should return a valid access token.
// The returned connector may be used with sql.OpenDB.
func NewAccessTokenConnector(dsn string, tokenProvider func() (string, error)) (driver.Connector, error) {
	_ = "STUB: not implemented"
	return *new(driver.Connector), nil
}
