//go:build go1.9
// +build go1.9

package mssql

import (
	"bytes"
	"errors"
)

const (
	jsonTag      = "json"
	tvpTag       = "tvp"
	tvpIdentity  = "@identity"
	skipTagValue = "-"
	sqlSeparator = "."
)

var (
	ErrorEmptyTVPTypeName = errors.New("TypeName must not be empty")
	ErrorTypeSlice        = errors.New("TVP must be slice type")
	ErrorTypeSliceIsEmpty = errors.New("TVP mustn't be null value")
	ErrorSkip             = errors.New("all fields mustn't skip")
	ErrorObjectName       = errors.New("wrong tvp name")
	ErrorWrongTyping      = errors.New("the number of elements in columnStr and tvpFieldIndexes do not align")
)

// TVP is driver type, which allows supporting Table Valued Parameters (TVP) in SQL Server
type TVP struct {
	//TypeName mustn't be default value
	TypeName string
	//Value must be the slice, mustn't be nil
	Value interface{}
}

func (tvp TVP) check() error { _ = "STUB: not implemented"; return nil }

func (tvp TVP) encode(schema, name string, columnStr []columnStruct, tvpFieldIndexes []int) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// The returned error is always nil

func (tvp TVP) columnTypes() ([]columnStruct, []int, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func IsSkipField(tvpTagValue string, isTvpValue bool, jsonTagValue string, isJsonTagValue bool) bool {
	_ = "STUB: not implemented"
	return false
}

func getSchemeAndName(tvpName string) (string, string, error) {
	_ = "STUB: not implemented"
	return "", "", nil
}

func getCountSQLSeparators(str string) int { _ = "STUB: not implemented"; return 0 }

// verify types https://golang.org/pkg/database/sql/
func (tvp TVP) createZeroType(fieldVal interface{}) interface{} {
	_ = "STUB: not implemented"
	return nil
}

// verify types https://golang.org/pkg/database/sql/
func (tvp TVP) verifyStandardTypeOnNull(buf *bytes.Buffer, tvpVal interface{}) bool {
	_ = "STUB: not implemented"
	return false
}
