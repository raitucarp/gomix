package qr_code

// reedSolomonDivisor returns the coefficients of the generator polynomial
// of the given degree, highest power first, leaving out the leading 1.
func reedSolomonDivisor(degree int) []byte {
	divisor := make([]byte, degree)
	divisor[degree-1] = 1
	root := byte(1)
	for range degree {
		for index := range divisor {
			divisor[index] = multiply(divisor[index], root)
			if index+1 < degree {
				divisor[index] ^= divisor[index+1]
			}
		}
		root = multiply(root, 2)
	}
	return divisor
}

// reedSolomonRemainder returns the error correction codewords of data,
// the remainder of its division by divisor.
func reedSolomonRemainder(data, divisor []byte) []byte {
	remainder := make([]byte, len(divisor))
	for _, codeword := range data {
		factor := codeword ^ remainder[0]
		copy(remainder, remainder[1:])
		remainder[len(remainder)-1] = 0
		for index, coefficient := range divisor {
			remainder[index] ^= multiply(coefficient, factor)
		}
	}
	return remainder
}
