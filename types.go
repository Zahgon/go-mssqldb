package mssql

import (
	"io"
	"reflect"
	"time"

	"github.com/denisenkom/go-mssqldb/internal/cp"
)

// fixed-length data types
// http://msdn.microsoft.com/en-us/library/dd341171.aspx
const (
	typeNull     = 0x1f
	typeInt1     = 0x30
	typeBit      = 0x32
	typeInt2     = 0x34
	typeInt4     = 0x38
	typeDateTim4 = 0x3a
	typeFlt4     = 0x3b
	typeMoney    = 0x3c
	typeDateTime = 0x3d
	typeFlt8     = 0x3e
	typeMoney4   = 0x7a
	typeInt8     = 0x7f
)

// variable-length data types
// http://msdn.microsoft.com/en-us/library/dd358341.aspx
const (
	// byte len types
	typeGuid            = 0x24
	typeIntN            = 0x26
	typeDecimal         = 0x37 // legacy
	typeNumeric         = 0x3f // legacy
	typeBitN            = 0x68
	typeDecimalN        = 0x6a
	typeNumericN        = 0x6c
	typeFltN            = 0x6d
	typeMoneyN          = 0x6e
	typeDateTimeN       = 0x6f
	typeDateN           = 0x28
	typeTimeN           = 0x29
	typeDateTime2N      = 0x2a
	typeDateTimeOffsetN = 0x2b
	typeChar            = 0x2f // legacy
	typeVarChar         = 0x27 // legacy
	typeBinary          = 0x2d // legacy
	typeVarBinary       = 0x25 // legacy

	// short length types
	typeBigVarBin  = 0xa5
	typeBigVarChar = 0xa7
	typeBigBinary  = 0xad
	typeBigChar    = 0xaf
	typeNVarChar   = 0xe7
	typeNChar      = 0xef
	typeXml        = 0xf1
	typeUdt        = 0xf0
	typeTvp        = 0xf3

	// long length types
	typeText    = 0x23
	typeImage   = 0x22
	typeNText   = 0x63
	typeVariant = 0x62
)
const _PLP_NULL = 0xFFFFFFFFFFFFFFFF
const _UNKNOWN_PLP_LEN = 0xFFFFFFFFFFFFFFFE
const _PLP_TERMINATOR = 0x00000000

// TVP COLUMN FLAGS
const _TVP_END_TOKEN = 0x00
const _TVP_ROW_TOKEN = 0x01

// TVP_COLMETADATA definition
// https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-tds/0dfc5367-a388-4c92-9ba4-4d28e775acbc
const (
	fDefault = 0x200
)

// TYPE_INFO rule
// http://msdn.microsoft.com/en-us/library/dd358284.aspx
type typeInfo struct {
	TypeId    uint8
	Size      int
	Scale     uint8
	Prec      uint8
	Buffer    []byte
	Collation cp.Collation
	UdtInfo   udtInfo
	XmlInfo   xmlInfo
	Reader    func(ti *typeInfo, r *tdsBuffer) (res interface{})
	Writer    func(w io.Writer, ti typeInfo, buf []byte) (err error)
}

// Common Language Runtime (CLR) Instances
// http://msdn.microsoft.com/en-us/library/dd357962.aspx
type udtInfo struct {
	//MaxByteSize         uint32
	DBName                string
	SchemaName            string
	TypeName              string
	AssemblyQualifiedName string
}

// XML Values
// http://msdn.microsoft.com/en-us/library/dd304764.aspx
type xmlInfo struct {
	SchemaPresent       uint8
	DBName              string
	OwningSchema        string
	XmlSchemaCollection string
}

func readTypeInfo(r *tdsBuffer) (res typeInfo) { _ = "STUB: not implemented"; return *new(typeInfo) }

// those are fixed length types

// all others are VARLENTYPE

// https://msdn.microsoft.com/en-us/library/dd358284.aspx
func writeTypeInfo(w io.Writer, ti *typeInfo) (err error) { _ = "STUB: not implemented"; return nil }

// those are fixed length
// https://msdn.microsoft.com/en-us/library/dd341171.aspx

// all others are VARLENTYPE

func writeFixedType(w io.Writer, ti typeInfo, buf []byte) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// https://msdn.microsoft.com/en-us/library/dd358341.aspx
func writeVarLen(w io.Writer, ti *typeInfo) (err error) { _ = "STUB: not implemented"; return nil }

// byle len types

// short len types

// LONGLEN_TYPE

// http://msdn.microsoft.com/en-us/library/ee780895.aspx
func decodeDateTim4(buf []byte) time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func encodeDateTim4(val time.Time) (buf []byte) { _ = "STUB: not implemented"; return nil }

// encodes datetime value
// type identifier is typeDateTimeN
func encodeDateTime(t time.Time) (res []byte) {
	_ = "STUB: not implemented"
	// base date in days since Jan 1st 1900
	return nil
}

// days since Jan 1st 1900 (same TZ as t)

// minimum and maximum possible

func decodeDateTime(buf []byte) time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func readFixedType(ti *typeInfo, r *tdsBuffer) interface{} { _ = "STUB: not implemented"; return nil }

func readByteLenType(ti *typeInfo, r *tdsBuffer) interface{} { _ = "STUB: not implemented"; return nil }

// a copy, because the backing array for ti.Buffer is reused
// and can be overwritten by the next row while this row waits
// in a buffered chan

func writeByteLenType(w io.Writer, ti typeInfo, buf []byte) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func readShortLenType(ti *typeInfo, r *tdsBuffer) interface{} {
	_ = "STUB: not implemented"
	return nil
}

// a copy, because the backing array for ti.Buffer is reused
// and can be overwritten by the next row while this row waits
// in a buffered chan

func writeShortLenType(w io.Writer, ti typeInfo, buf []byte) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func readLongLenType(ti *typeInfo, r *tdsBuffer) interface{} {
	_ = "STUB: not implemented"
	// information about this format can be found here:
	// http://msdn.microsoft.com/en-us/library/dd304783.aspx
	// and here:
	// http://msdn.microsoft.com/en-us/library/dd357254.aspx
	return nil
}

// ignore timestamp

func writeLongLenType(w io.Writer, ti typeInfo, buf []byte) (err error) {
	_ = "STUB: not implemented"
	//textptr
	return nil
}

//timestamp?

func readCollation(r *tdsBuffer) (res cp.Collation) {
	_ = "STUB: not implemented"
	return *new(cp.Collation)
}

func writeCollation(w io.Writer, col cp.Collation) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// reads variant value
// http://msdn.microsoft.com/en-us/library/dd303302.aspx
func readVariantType(ti *typeInfo, r *tdsBuffer) interface{} { _ = "STUB: not implemented"; return nil }

// max length, ignoring

// max length, ignoring

// max length, ignoring

// partially length prefixed stream
// http://msdn.microsoft.com/en-us/library/dd340469.aspx
func readPLPType(ti *typeInfo, r *tdsBuffer) interface{} { _ = "STUB: not implemented"; return nil }

// null

// size unknown

func writePLPType(w io.Writer, ti typeInfo, buf []byte) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func readVarLen(ti *typeInfo, r *tdsBuffer) { _ = "STUB: not implemented"; return }

// byle len types

// dbname

// owning schema

// xml schema collection

// short len types

// LONGLEN_TYPE

// ignore tablenames

// ignore tablenames

func decodeMoney(buf []byte) []byte { _ = "STUB: not implemented"; return nil }

func decodeMoney4(buf []byte) []byte { _ = "STUB: not implemented"; return nil }

func decodeGuid(buf []byte) []byte { _ = "STUB: not implemented"; return nil }

func decodeDecimal(prec uint8, scale uint8, buf []byte) []byte {
	_ = "STUB: not implemented"
	return nil
}

// http://msdn.microsoft.com/en-us/library/ee780895.aspx
func decodeDateInt(buf []byte) (days int) { _ = "STUB: not implemented"; return 0 }

func decodeDate(buf []byte) time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func encodeDate(val time.Time) (buf []byte) { _ = "STUB: not implemented"; return nil }

func decodeTimeInt(scale uint8, buf []byte) (sec int, ns int) {
	_ = "STUB: not implemented"
	return 0, 0
}

// calculate size of time field in bytes
func calcTimeSize(scale int) int { _ = "STUB: not implemented"; return 0 }

// writes time value into a field buffer
// buffer should be at least calcTimeSize long
func encodeTimeInt(seconds, ns, scale int, buf []byte) { _ = "STUB: not implemented"; return }

func decodeTime(scale uint8, buf []byte) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func encodeTime(hour, minute, second, ns, scale int) (buf []byte) {
	_ = "STUB: not implemented"
	return nil
}

func decodeDateTime2(scale uint8, buf []byte) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func encodeDateTime2(val time.Time, scale int) (buf []byte) { _ = "STUB: not implemented"; return nil }

func decodeDateTimeOffset(scale uint8, buf []byte) time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// in mins

func encodeDateTimeOffset(val time.Time, scale int) (buf []byte) {
	_ = "STUB: not implemented"
	return nil
}

// returns days since Jan 1st 0001 in Gregorian calendar
func gregorianDays(year, yearday int) int { _ = "STUB: not implemented"; return 0 }

func dateTime2(t time.Time) (days int, seconds int, ns int) {
	_ = "STUB: not implemented"
	// days since Jan 1 1 (in same TZ as t)
	return 0, 0, 0
}

func decodeChar(col cp.Collation, buf []byte) string { _ = "STUB: not implemented"; return "" }

func decodeUcs2(buf []byte) string { _ = "STUB: not implemented"; return "" }

func decodeNChar(buf []byte) string { _ = "STUB: not implemented"; return "" }

func decodeXml(ti typeInfo, buf []byte) string { _ = "STUB: not implemented"; return "" }

func decodeUdt(ti typeInfo, buf []byte) []byte {
	_ = "STUB: not implemented"

	// makes go/sql type instance as described below
	// It should return
	// the value type that can be used to scan types into. For example, the database
	// column type "bigint" this should return "reflect.TypeOf(int64(0))".
	return nil
}

func makeGoLangScanType(ti typeInfo) reflect.Type {
	_ = "STUB: not implemented"
	return *new(reflect.Type)
}

func makeDecl(ti typeInfo) string { _ = "STUB: not implemented"; return "" }

// maybe we should use something else here
// this is tested in TestNull

// makes go/sql type name as described below
// RowsColumnTypeDatabaseTypeName may be implemented by Rows. It should return the
// database system type name without the length. Type names should be uppercase.
// Examples of returned types: "VARCHAR", "NVARCHAR", "VARCHAR2", "CHAR", "TEXT",
// "DECIMAL", "SMALLINT", "INT", "BIGINT", "BOOL", "[]BIGINT", "JSONB", "XML",
// "TIMESTAMP".
func makeGoLangTypeName(ti typeInfo) string { _ = "STUB: not implemented"; return "" }

// makes go/sql type length as described below
// It should return the length
// of the column type if the column is a variable length type. If the column is
// not a variable length type ok should return false.
// If length is not limited other than system limits, it should return math.MaxInt64.
// The following are examples of returned values for various types:
//
//	TEXT          (math.MaxInt64, true)
//	varchar(10)   (10, true)
//	nvarchar(10)  (10, true)
//	decimal       (0, false)
//	int           (0, false)
//	bytea(30)     (30, true)
func makeGoLangTypeLength(ti typeInfo) (int64, bool) { _ = "STUB: not implemented"; return 0, false }

// makes go/sql type precision and scale as described below
// It should return the length
// of the column type if the column is a variable length type. If the column is
// not a variable length type ok should return false.
// If length is not limited other than system limits, it should return math.MaxInt64.
// The following are examples of returned values for various types:
//
//	TEXT          (math.MaxInt64, true)
//	varchar(10)   (10, true)
//	nvarchar(10)  (10, true)
//	decimal       (0, false)
//	int           (0, false)
//	bytea(30)     (30, true)
func makeGoLangTypePrecisionScale(ti typeInfo) (int64, int64, bool) {
	_ = "STUB: not implemented"
	return 0, 0, false
}
