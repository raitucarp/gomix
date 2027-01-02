package element

import "strconv"

// IconSize is the width and height of an icon a link offers, so the
// browser can pick the one that fits where it shows: IconSquare(32),
// IconRectangle(64, 32), or IconSizeAny for a drawing that scales.
type IconSize string

// IconSizeAny marks an icon that scales to any size, as an SVG does.
const IconSizeAny IconSize = "any"

// IconSquare is a square icon, pixels wide and high.
func IconSquare(pixels int) IconSize {
	return IconRectangle(pixels, pixels)
}

// IconRectangle is an icon width pixels wide and height pixels high.
func IconRectangle(width int, height int) IconSize {
	return IconSize(strconv.Itoa(width) + "x" + strconv.Itoa(height))
}
