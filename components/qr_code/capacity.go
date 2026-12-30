package qr_code

// The highest and lowest QR code versions. Version v is 17 + 4v modules
// wide.
const (
	minimumVersion = 1
	maximumVersion = 40
)

// errorCorrectionPerBlock is the number of error correction codewords in
// each block, by error correction level and version.
var errorCorrectionPerBlock = [4][maximumVersion + 1]int{
	{0, 7, 10, 15, 20, 26, 18, 20, 24, 30, 18, 20, 24, 26, 30, 22, 24, 28, 30, 28, 28, 28, 28, 30, 30, 26, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26, 26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28},
	{0, 13, 22, 18, 26, 18, 24, 18, 22, 20, 24, 28, 26, 24, 20, 30, 24, 28, 28, 26, 30, 28, 30, 30, 30, 30, 28, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
	{0, 17, 28, 22, 16, 22, 28, 26, 26, 24, 28, 24, 28, 22, 24, 24, 30, 28, 28, 26, 28, 30, 24, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30, 30},
}

// blockCount is the number of blocks the codewords are split into, by
// error correction level and version.
var blockCount = [4][maximumVersion + 1]int{
	{0, 1, 1, 1, 1, 1, 2, 2, 2, 2, 4, 4, 4, 4, 4, 6, 6, 6, 6, 7, 8, 8, 9, 9, 10, 12, 12, 12, 13, 14, 15, 16, 17, 18, 19, 19, 20, 21, 22, 24, 25},
	{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16, 17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49},
	{0, 1, 1, 2, 2, 4, 4, 6, 6, 8, 8, 8, 10, 12, 16, 12, 17, 16, 18, 21, 20, 23, 23, 25, 27, 29, 34, 34, 35, 38, 40, 43, 45, 48, 51, 53, 56, 59, 62, 65, 68},
	{0, 1, 1, 2, 4, 4, 4, 5, 6, 8, 8, 11, 11, 16, 16, 18, 16, 19, 21, 25, 25, 25, 34, 30, 32, 35, 37, 40, 42, 45, 48, 51, 54, 57, 60, 63, 66, 70, 74, 77, 81},
}

// sideLength returns the number of modules across a code of version.
func sideLength(version int) int {
	return version*4 + 17
}

// alignmentCount returns how many alignment pattern positions there are
// along each side of a code of version 2 or higher.
func alignmentCount(version int) int {
	return version/7 + 2
}

// rawDataModules returns the number of modules of a code of version that
// hold codewords: all of them but the function patterns.
func rawDataModules(version int) int {
	modules := (16*version+128)*version + 64
	if version >= 2 {
		count := alignmentCount(version)
		modules -= (25*count-10)*count - 55
		if version >= 7 {
			modules -= 36
		}
	}
	return modules
}

// dataCodewords returns how many codewords of data a code of version and
// level holds.
func dataCodewords(version int, level ErrorCorrection) int {
	row := level.index()
	return rawDataModules(version)/8 - errorCorrectionPerBlock[row][version]*blockCount[row][version]
}

// characterCountBits returns the width of the byte count of a byte mode
// segment in a code of version.
func characterCountBits(version int) int {
	if version <= 9 {
		return 8
	}
	return 16
}

// smallestVersion returns the smallest version that holds count bytes at
// level, and false if none does.
func smallestVersion(count int, level ErrorCorrection) (int, bool) {
	for version := minimumVersion; version <= maximumVersion; version++ {
		if count >= 1<<characterCountBits(version) {
			continue
		}
		if 4+characterCountBits(version)+count*8 <= dataCodewords(version, level)*8 {
			return version, true
		}
	}
	return 0, false
}
