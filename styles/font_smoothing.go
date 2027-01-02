package styles

// Antialiased smooths text at the level of the pixel, as Tailwind CSS
// antialiased does.
func Antialiased() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(webkitFontSmoothingProp): "antialiased",
			string(mozOsxFontSmoothingProp): "grayscale",
		}
	}
}

// SubpixelAntialiased smooths text at the level of the subpixel, the
// platform's default, as Tailwind CSS subpixel-antialiased does.
func SubpixelAntialiased() ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			string(webkitFontSmoothingProp): "auto",
			string(mozOsxFontSmoothingProp): "auto",
		}
	}
}

// Antialiazed smooths text at the level of the pixel.
//
// Deprecated: misspelt; use Antialiased.
func Antialiazed() ApplyProp { return Antialiased() }

// SubPixelAntialiazed smooths text at the level of the subpixel.
//
// Deprecated: misspelt; use SubpixelAntialiased.
func SubPixelAntialiazed() ApplyProp { return SubpixelAntialiased() }
