// Copyright 2017 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// bach splits a single script containing multiple batches separated by
// a keyword into multiple scripts.
package batch

// Split the provided SQL into multiple sql scripts based on a given
// separator, often "GO". It also allows escaping newlines with a
// backslash.
func Split(sql, separator string) []string { _ = "STUB: not implemented"; return nil }

const debugPrintStateName = false

func printStateName(name string, l *lexer) { _ = "STUB: not implemented"; return }

func hasPrefixFold(s, sep string) bool { _ = "STUB: not implemented"; return false }

type lexer struct {
	Sql   string
	Sep   string
	At    int
	Start int

	Skip []int

	Batch []string
}

func (l *lexer) Add(b string) { _ = "STUB: not implemented"; return }

func (l *lexer) Next() bool { _ = "STUB: not implemented"; return false }

func (l *lexer) AddCurrent(count int64) bool { _ = "STUB: not implemented"; return false }

// Limit the number of counts for sanity.

type stateFn func(*lexer) stateFn

const (
	lineComment  = "--"
	leftComment  = "/*"
	rightComment = "*/"
)

func stateSep(l *lexer) stateFn { _ = "STUB: not implemented"; return *new(stateFn) }

func stateText(l *lexer) stateFn { _ = "STUB: not implemented"; return *new(stateFn) }

func stateWhitespace(l *lexer) stateFn { _ = "STUB: not implemented"; return *new(stateFn) }

func stateLineComment(l *lexer) stateFn { _ = "STUB: not implemented"; return *new(stateFn) }

func stateMultiComment(l *lexer) stateFn { _ = "STUB: not implemented"; return *new(stateFn) }

func stateString(l *lexer) stateFn { _ = "STUB: not implemented"; return *new(stateFn) }
