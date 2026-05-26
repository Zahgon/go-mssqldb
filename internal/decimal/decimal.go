package decimal

import (
	"math/big"
)

// Decimal represents decimal type in the Microsoft Open Specifications: http://msdn.microsoft.com/en-us/library/ee780893.aspx
type Decimal struct {
	integer  [4]uint32 // Little-endian
	positive bool
	prec     uint8
	scale    uint8
}

var (
	scaletblflt64 [39]float64
	int10         big.Int
	int1e5        big.Int
)

func init() {
	var acc float64 = 1
	for i := 0; i <= 38; i++ {
		scaletblflt64[i] = acc
		acc *= 10
	}

	int10.SetInt64(10)
	int1e5.SetInt64(1e5)
}

const autoScale = 100

// SetInteger sets the ind'th element in the integer array
func (d *Decimal) SetInteger(integer uint32, ind uint8) { _ = "STUB: not implemented"; return }

// SetPositive sets the positive member
func (d *Decimal) SetPositive(positive bool) { _ = "STUB: not implemented"; return }

// SetPrec sets the prec member
func (d *Decimal) SetPrec(prec uint8) {
	_ = "STUB: not implemented"

	// SetScale sets the scale member
	return
}

func (d *Decimal) SetScale(scale uint8) {
	_ = "STUB: not implemented"

	// IsPositive returns true if the Decimal is positive
	return
}

func (d *Decimal) IsPositive() bool {
	_ = "STUB: not implemented"

	// ToFloat64 converts decimal to a float64
	return false
}

func (d Decimal) ToFloat64() float64 { _ = "STUB: not implemented"; return 0 }

// BigInt converts decimal to a bigint
func (d Decimal) BigInt() big.Int { _ = "STUB: not implemented"; return *new(big.Int) }

// Bytes converts decimal to a scaled byte slice
func (d Decimal) Bytes() []byte { _ = "STUB: not implemented"; return nil }

// UnscaledBytes converts decimal to a unscaled byte slice
func (d Decimal) UnscaledBytes() []byte { _ = "STUB: not implemented"; return nil }

// String converts decimal to a string
func (d Decimal) String() string { _ = "STUB: not implemented"; return "" }

// Float64ToDecimal converts float64 to decimal
func Float64ToDecimal(f float64) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

// Float64ToDecimalScale converts float64 to decimal; user can specify the scale
func Float64ToDecimalScale(f float64, scale uint8) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

// Int64ToDecimalScale converts float64 to decimal; user can specify the scale
func Int64ToDecimalScale(v int64, scale uint8) Decimal {
	_ = "STUB: not implemented"
	return *new(Decimal)
}

// Special case - can't negate

// StringToDecimalScale converts string to decimal
func StringToDecimalScale(v string, outScale uint8) (Decimal, error) {
	_ = "STUB: not implemented"
	return *new(Decimal), nil
}

// ScaleBytes converts a stringified decimal to a scaled byte slice
func ScaleBytes(s string, scale uint8) []byte { _ = "STUB: not implemented"; return nil }
