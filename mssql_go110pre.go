//go:build !go1.10
// +build !go1.10

package mssql

func (r *Result) LastInsertId() (int64, error) { _ = "STUB: not implemented"; return 0, nil }
