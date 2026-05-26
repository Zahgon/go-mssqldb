//go:build go1.9
// +build go1.9

package mssql

import (
	"database/sql/driver"
	"time"
	// "github.com/cockroachdb/apd"
)

// Type alias provided for compatibility.

type MssqlDriver = Driver           // Deprecated: users should transition to the new name when possible.
type MssqlBulk = Bulk               // Deprecated: users should transition to the new name when possible.
type MssqlBulkOptions = BulkOptions // Deprecated: users should transition to the new name when possible.
type MssqlConn = Conn               // Deprecated: users should transition to the new name when possible.
type MssqlResult = Result           // Deprecated: users should transition to the new name when possible.
type MssqlRows = Rows               // Deprecated: users should transition to the new name when possible.
type MssqlStmt = Stmt               // Deprecated: users should transition to the new name when possible.

var _ driver.NamedValueChecker = &Conn{}

// VarChar parameter types.
type VarChar string

type NVarCharMax string
type VarCharMax string

// DateTime1 encodes parameters to original DateTime SQL types.
type DateTime1 time.Time

// DateTimeOffset encodes parameters to DateTimeOffset, preserving the UTC offset.
type DateTimeOffset time.Time

func convertInputParameter(val interface{}) (interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// case *apd.Decimal:
// 	return nil

func (c *Conn) CheckNamedValue(nv *driver.NamedValue) error { _ = "STUB: not implemented"; return nil }

// don't allow pointer to a pointer, only pointer to a value can be handled
// correctly

// Unwrap the Out value and check the inner value.

// if we replace with nil we would lose type information

// By default the return value should be zero.

func (s *Stmt) makeParamExtra(val driver.Value) (res param, err error) {
	_ = "STUB: not implemented"
	return *new(param), nil
}

// currently zero forces varchar(max)

// currently zero forces nvarchar(max)

func scanIntoOut(name string, fromServer, scanInto interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func isOutputValue(val driver.Value) bool { _ = "STUB: not implemented"; return false }
