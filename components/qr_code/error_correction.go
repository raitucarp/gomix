package qr_code

// ErrorCorrection is how much of a QR code can be damaged or covered and
// still be read. Higher levels make denser codes for the same text.
type ErrorCorrection string

const (
	// ErrorCorrectionLow recovers about 7% of the code.
	ErrorCorrectionLow ErrorCorrection = "L"
	// ErrorCorrectionMedium recovers about 15% of the code.
	ErrorCorrectionMedium ErrorCorrection = "M"
	// ErrorCorrectionQuartile recovers about 25% of the code.
	ErrorCorrectionQuartile ErrorCorrection = "Q"
	// ErrorCorrectionHigh recovers about 30% of the code, enough for a
	// small logo over its centre.
	ErrorCorrectionHigh ErrorCorrection = "H"
)

// index returns the level's row in the capacity tables: low, medium,
// quartile, high.
func (level ErrorCorrection) index() int {
	switch level {
	case ErrorCorrectionLow:
		return 0
	case ErrorCorrectionQuartile:
		return 2
	case ErrorCorrectionHigh:
		return 3
	default:
		return 1
	}
}

// formatBits returns the two bits that name the level in a code's format
// information.
func (level ErrorCorrection) formatBits() int {
	return [...]int{1, 0, 3, 2}[level.index()]
}
