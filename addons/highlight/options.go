package highlight

// settings is how the addon highlights.
type settings struct {
	light                 StyleName
	dark                  StyleName
	lineNumbers           bool
	transparentBackground bool
	tabSize               int
}

// defaults are the settings an addon starts from: Catppuccin's Latte style
// in light mode and its Mocha style in dark mode, and tabs four spaces
// wide.
func defaults() settings {
	return settings{light: StyleCatppuccinLatte, dark: StyleCatppuccinMocha, tabSize: 4}
}

// Option changes how the addon highlights.
type Option func(*settings)

// Light picks the style of light mode.
func Light(style StyleName) Option {
	return func(s *settings) { s.light = style }
}

// Dark picks the style of dark mode.
func Dark(style StyleName) Option {
	return func(s *settings) { s.dark = style }
}

// Both uses one style in light mode and dark mode.
func Both(style StyleName) Option {
	return func(s *settings) { s.light, s.dark = style, style }
}

// LineNumbers numbers the lines of every block, not only the blocks that
// ask with data-line-numbers.
func LineNumbers() Option {
	return func(s *settings) { s.lineNumbers = true }
}

// TransparentBackground keeps the background of the element around each
// block instead of painting the style's own.
func TransparentBackground() Option {
	return func(s *settings) { s.transparentBackground = true }
}

// TabSize sets how many spaces wide a tab shows; four unless set.
func TabSize(spaces int) Option {
	return func(s *settings) { s.tabSize = spaces }
}
