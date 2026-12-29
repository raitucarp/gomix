package qr_code

// automaticMask asks encode to choose the mask that scores best.
const automaticMask = -1

// encode returns the modules of the smallest QR code holding text at
// level, with mask, or the best mask when it is automaticMask. It returns
// false when the text is too long for any code.
func encode(text []byte, level ErrorCorrection, mask int) (*matrix, bool) {
	version, fits := smallestVersion(len(text), level)
	if !fits {
		return nil, false
	}
	return encodeVersion(text, version, level, mask), true
}

// encodeVersion returns the modules of a code of version holding text,
// which must fit it.
func encodeVersion(text []byte, version int, level ErrorCorrection, mask int) *matrix {
	grid := newMatrix(version)
	grid.drawFunctionPatterns(version, level)
	grid.drawCodewords(interleave(encodeData(text, version, level), version, level))

	if mask == automaticMask {
		best := 0
		for candidate := range maskCount {
			trial := grid.clone()
			trial.applyMask(candidate)
			trial.drawFormat(level, candidate)
			if score := trial.penalty(); candidate == 0 || score < best {
				best, mask = score, candidate
			}
		}
	}
	grid.applyMask(mask)
	grid.drawFormat(level, mask)
	return grid
}
