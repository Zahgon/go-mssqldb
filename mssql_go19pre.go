//go:build !go1.9
// +build !go1.9

package mssql

import (
	"database/sql/driver"
)

func (s *Stmt) makeParamExtra(val driver.Value) (param, error) {
	_ = "STUB: not implemented"
	return *new(param), nil
}

func scanIntoOut(name string, fromServer, scanInto interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func isOutputValue(val driver.Value) bool { _ = "STUB: not implemented"; return false }
