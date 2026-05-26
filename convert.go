package mssql

import (
	"errors"
	"reflect"
)

// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Type conversions for Scan.

// This file was imported from database.sql.convert for go 1.10.3 with minor modifications to get
// convertAssign function
// This function is used internally by sql to convert values during call to Scan, we need same
// logic to return values for OUTPUT parameters.
// TODO: sql library should instead expose function defaultCheckNamedValue to be callable by drivers

var errNilPtr = errors.New("destination pointer is nil") // embedded in descriptive error

// convertAssign copies to dest the value in src, converting it if possible.
// An error is returned if the copy would result in loss of information.
// dest should be a pointer type.
func convertAssign(dest, src interface{}) error {
	_ = "STUB: not implemented"
	// Common cases, without reflect.
	return nil
}

// The following conversions use a string value as an intermediate representation
// to convert between various numeric types.
//
// This also allows scanning into user defined types such as "type Int int64".
// For symmetry, also check for string destination types.

func strconvErr(err error) error { _ = "STUB: not implemented"; return nil }

func cloneBytes(b []byte) []byte { _ = "STUB: not implemented"; return nil }

func asString(src interface{}) string { _ = "STUB: not implemented"; return "" }

func asBytes(buf []byte, rv reflect.Value) (b []byte, ok bool) {
	_ = "STUB: not implemented"
	return nil, false
}
