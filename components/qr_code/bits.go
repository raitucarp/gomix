package qr_code

// bitBuffer is a sequence of bits, most significant first.
type bitBuffer []bool

// append adds the low count bits of value.
func (buffer *bitBuffer) append(value, count int) {
	for bit := count - 1; bit >= 0; bit-- {
		*buffer = append(*buffer, value>>bit&1 == 1)
	}
}

// bytes packs the bits into bytes; the last byte is padded with zeros.
func (buffer bitBuffer) bytes() []byte {
	packed := make([]byte, (len(buffer)+7)/8)
	for index, bit := range buffer {
		if bit {
			packed[index/8] |= 1 << (7 - index%8)
		}
	}
	return packed
}
