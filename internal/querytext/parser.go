// Package querytext is the old query parser and parameter substitute process.
// Do not use on new code.
//
// This package is not subject to any API compatibility guarantee.
package querytext

import (
	"bytes"
)

type parser struct {
	r          *bytes.Reader
	w          bytes.Buffer
	paramCount int
	paramMax   int

	// using map as a set
	namedParams map[string]bool
}

func (p *parser) next() (rune, bool) { _ = "STUB: not implemented"; return 0, false }

func (p *parser) unread() { _ = "STUB: not implemented"; return }

func (p *parser) write(ch rune) { _ = "STUB: not implemented"; return }

type stateFunc func(*parser) stateFunc

// ParseParams rewrites the query from using "?" placeholders
// to using "@pN" parameter names that SQL Server will accept.
//
// This function and package is not subject to any API compatibility guarantee.
func ParseParams(query string) (string, int) { _ = "STUB: not implemented"; return "", 0 }

func parseNormal(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseOrdinalParameter(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseNamedParameter(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseQuote(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseDoubleQuote(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseBracket(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseLineComment(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }

func parseComment(p *parser) stateFunc { _ = "STUB: not implemented"; return *new(stateFunc) }
