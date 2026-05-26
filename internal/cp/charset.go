package cp

type charsetMap struct {
	sb [256]rune    // single byte runes, -1 for a double byte character lead byte
	db map[int]rune // double byte runes
}

func collation2charset(col Collation) *charsetMap {
	_ = "STUB: not implemented"
	// http://msdn.microsoft.com/en-us/library/ms144250.aspx
	// http://msdn.microsoft.com/en-us/library/ms144250(v=sql.105).aspx
	return nil
}

// http://technet.microsoft.com/en-us/library/aa176553(v=sql.80).aspx

func CharsetToUTF8(col Collation, s []byte) string { _ = "STUB: not implemented"; return "" }
