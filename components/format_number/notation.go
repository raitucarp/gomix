package formatnumber

// Notation is how a number is written: in full, compact (1.2K) or with an
// exponent (1.2E3).
type Notation string

const (
	// NotationStandard writes the number in full.
	NotationStandard Notation = "standard"
	// NotationCompact shortens large numbers with a word or suffix.
	NotationCompact Notation = "compact"
	// NotationScientific writes a mantissa and a power of ten.
	NotationScientific Notation = "scientific"
	// NotationEngineering is scientific notation with powers of ten that
	// are multiples of three.
	NotationEngineering Notation = "engineering"
)

// CompactDisplay chooses between the short and long words of compact
// notation: 1.2K or 1.2 thousand.
type CompactDisplay string

const (
	CompactDisplayShort CompactDisplay = "short"
	CompactDisplayLong  CompactDisplay = "long"
)
