//go:build go1.10
// +build go1.10

package mssql

import (
	"context"
	"database/sql/driver"
)

var _ driver.Connector = &Connector{}
var _ driver.SessionResetter = &Conn{}

func (c *Conn) ResetSession(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Connect to the server and return a TDS connection.
func (c *Connector) Connect(ctx context.Context) (driver.Conn, error) {
	_ = "STUB: not implemented"
	return *new(driver.Conn), nil
}

// Driver underlying the Connector.
func (c *Connector) Driver() driver.Driver { _ = "STUB: not implemented"; return *new(driver.Driver) }

func (r *Result) LastInsertId() (int64, error) { _ = "STUB: not implemented"; return 0, nil }
