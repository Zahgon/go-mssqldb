package mssql

import (
	"context"
)

type Bulk struct {
	// ctx is used only for AddRow and Done methods.
	// This could be removed if AddRow and Done accepted
	// a ctx field as well, which is available with the
	// database/sql call.
	ctx context.Context

	cn          *Conn
	metadata    []columnStruct
	bulkColumns []columnStruct
	columnsName []string
	tablename   string
	numRows     int

	headerSent bool
	Options    BulkOptions
	Debug      bool
}
type BulkOptions struct {
	CheckConstraints  bool
	FireTriggers      bool
	KeepNulls         bool
	KilobytesPerBatch int
	RowsPerBatch      int
	Order             []string
	Tablock           bool
}

type DataValue interface{}

const (
	sqlDateFormat     = "2006-01-02"
	sqlDateTimeFormat = "2006-01-02 15:04:05.999999999Z07:00"
	sqlTimeFormat     = "15:04:05.9999999"
)

func (cn *Conn) CreateBulk(table string, columns []string) (_ *Bulk) {
	_ = "STUB: not implemented"
	return nil
}

func (cn *Conn) CreateBulkContext(ctx context.Context, table string, columns []string) (_ *Bulk) {
	_ = "STUB: not implemented"
	return nil
}

func (b *Bulk) sendBulkCommand(ctx context.Context) (err error) {
	_ = "STUB: not implemented"
	//get table columns info
	return nil
}

//match the columns

//send udt as binary

//create the bulk command

//columns definitions

//options

// Send the columns metadata.

// AddRow immediately writes the row to the destination table.
// The arguments are the row values in the order they were specified.
func (b *Bulk) AddRow(row []interface{}) (err error) { _ = "STUB: not implemented"; return nil }

func (b *Bulk) makeRowData(row []interface{}) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *Bulk) Done() (rowcount int64, err error) {
	_ = "STUB: not implemented"

	// no rows had been sent
	return 0, nil
}

//     curcmd

//rowcount 0

//rowcount 0

func (b *Bulk) createColMetadata() []byte { _ = "STUB: not implemented"; return nil }

// token
// column count

//  usertype, always 0?

func (b *Bulk) getMetadata(ctx context.Context) (err error) { _ = "STUB: not implemented"; return nil }

// Get columns info.

func (b *Bulk) makeParam(val DataValue, col columnStruct) (res param, err error) {
	_ = "STUB: not implemented"
	return *new(param), nil
}

// case typeMoney, typeMoney4, typeMoneyN:

// first byte length written by typeInfo.writer

// second byte sign

// reverse the bytes

func (b *Bulk) dlogf(ctx context.Context, format string, v ...interface{}) {
	_ = "STUB: not implemented"
	return
}
