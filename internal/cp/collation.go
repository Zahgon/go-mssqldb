package cp

// http://msdn.microsoft.com/en-us/library/dd340437.aspx

type Collation struct {
	LcidAndFlags uint32
	SortId       uint8
}

func (c Collation) getLcid() uint32 { _ = "STUB: not implemented"; return 0 }

func (c Collation) getFlags() uint32 { _ = "STUB: not implemented"; return 0 }

func (c Collation) getVersion() uint32 { _ = "STUB: not implemented"; return 0 }
