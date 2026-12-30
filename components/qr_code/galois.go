package qr_code

// multiply returns the product of two elements of the Galois field
// GF(2^8) with the QR code's reducing polynomial, x^8 + x^4 + x^3 + x^2 + 1.
func multiply(left, right byte) byte {
	var product byte
	for bit := 7; bit >= 0; bit-- {
		carry := product >> 7
		product = product<<1 ^ carry*0x1d
		product ^= (right >> bit & 1) * left
	}
	return product
}
