package formatbyte

// Unit is what the value counts: bytes or bits.
type Unit string

const (
	UnitByte Unit = "byte"
	UnitBit  Unit = "bit"
)

// UnitSystem is the base units are scaled by.
type UnitSystem string

const (
	// UnitSystemDecimal scales by powers of 1000: kB, MB, GB.
	UnitSystemDecimal UnitSystem = "decimal"
	// UnitSystemBinary scales by powers of 1024: KiB, MiB, GiB.
	UnitSystemBinary UnitSystem = "binary"
)

// UnitDisplay is how the unit is written: 1.5 kB, 1.5kB or 1.5
// kilobytes.
type UnitDisplay string

const (
	UnitDisplayShort  UnitDisplay = "short"
	UnitDisplayNarrow UnitDisplay = "narrow"
	UnitDisplayLong   UnitDisplay = "long"
)
