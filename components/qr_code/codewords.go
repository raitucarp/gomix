package qr_code

// The bytes that fill the data codewords after the text, in turn.
const (
	firstPadding  = 0xec
	secondPadding = 0x11
)

// encodeData returns the data codewords of a code of version and level
// holding text as one byte mode segment.
func encodeData(text []byte, version int, level ErrorCorrection) []byte {
	capacity := dataCodewords(version, level) * 8
	var bits bitBuffer
	bits.append(0b0100, 4)
	bits.append(len(text), characterCountBits(version))
	for _, character := range text {
		bits.append(int(character), 8)
	}
	bits.append(0, min(4, capacity-len(bits)))
	bits.append(0, (8-len(bits)%8)%8)

	data := bits.bytes()
	for padding := firstPadding; len(data) < capacity/8; padding ^= firstPadding ^ secondPadding {
		data = append(data, byte(padding))
	}
	return data
}

// interleave splits data into the blocks of a code of version and level,
// adds each block's error correction codewords, and interleaves them into
// the order they are drawn in.
func interleave(data []byte, version int, level ErrorCorrection) []byte {
	row := level.index()
	blocks := blockCount[row][version]
	correctionLength := errorCorrectionPerBlock[row][version]
	rawCodewords := rawDataModules(version) / 8
	shortBlocks := blocks - rawCodewords%blocks
	shortLength := rawCodewords / blocks

	divisor := reedSolomonDivisor(correctionLength)
	split := make([][]byte, blocks)
	offset := 0
	for index := range split {
		length := shortLength - correctionLength
		if index >= shortBlocks {
			length++
		}
		block := append([]byte{}, data[offset:offset+length]...)
		offset += length
		correction := reedSolomonRemainder(block, divisor)
		if index < shortBlocks {
			block = append(block, 0)
		}
		split[index] = append(block, correction...)
	}

	result := make([]byte, 0, rawCodewords)
	for position := range shortLength + 1 {
		for index, block := range split {
			if position == shortLength-correctionLength && index < shortBlocks {
				continue
			}
			result = append(result, block[position])
		}
	}
	return result
}
