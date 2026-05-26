package mssql

import (
	"context"
	"database/sql/driver"
)

type copyin struct {
	cn       *Conn
	bulkcopy *Bulk
	closed   bool
}

type serializableBulkConfig struct {
	TableName   string
	ColumnsName []string
	Options     BulkOptions
}

func (d *Driver) OpenConnection(dsn string) (*Conn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *Conn) prepareCopyIn(ctx context.Context, query string) (_ driver.Stmt, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Stmt), nil
}

func CopyIn(table string, options BulkOptions, columns ...string) string {
	_ = "STUB: not implemented"
	return ""
}

func (ci *copyin) NumInput() int { _ = "STUB: not implemented"; return 0 }

func (ci *copyin) Query(v []driver.Value) (r driver.Rows, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Rows), nil
}

func (ci *copyin) Exec(v []driver.Value) (r driver.Result, err error) {
	_ = "STUB: not implemented"
	return *new(driver.Result), nil
}

func (ci *copyin) Close() (err error) { _ = "STUB: not implemented"; return nil }
