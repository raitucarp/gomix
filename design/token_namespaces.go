package design

import "github.com/raitucarp/gomix/theme"

// namespaceToken says how the variables of a theme namespace become
// tokens: the group they go in, their type, and how their values are
// written and read.
type namespaceToken struct {
	group string
	kind  string
	write func(css string) (any, bool)
	read  func(token any) (string, bool)
}

// namespaceTokens covers every namespace whose values the format has a
// type for. Text becomes typography tokens; the other namespaces, and
// values a type cannot hold, keep their CSS in gomix's extension.
var namespaceTokens = map[theme.Namespace]namespaceToken{
	theme.Color:       {"color", "color", colorToken, colorCSS},
	theme.Font:        {"font", "fontFamily", fontFamilyToken, fontFamilyCSS},
	theme.FontWeight:  {"fontWeight", "fontWeight", numberToken, fontWeightCSS},
	theme.Tracking:    {"tracking", "dimension", dimensionToken, dimensionCSS},
	theme.Leading:     {"leading", "number", numberToken, numberCSS},
	theme.Breakpoint:  {"breakpoint", "dimension", dimensionToken, dimensionCSS},
	theme.Container:   {"container", "dimension", dimensionToken, dimensionCSS},
	theme.Spacing:     {"spacing", "dimension", dimensionToken, dimensionCSS},
	theme.Radius:      {"radius", "dimension", dimensionToken, dimensionCSS},
	theme.Blur:        {"blur", "dimension", dimensionToken, dimensionCSS},
	theme.Perspective: {"perspective", "dimension", dimensionToken, dimensionCSS},
	theme.Shadow:      {"shadow", "shadow", shadowToken, shadowCSS},
	theme.InsetShadow: {"insetShadow", "shadow", shadowToken, shadowCSS},
	theme.DropShadow:  {"dropShadow", "shadow", shadowToken, shadowCSS},
	theme.TextShadow:  {"textShadow", "shadow", shadowToken, shadowCSS},
	theme.Ease:        {"ease", "cubicBezier", cubicBezierToken, cubicBezierCSS},
}

// typographyGroup is the group text styles go in, and roleGroup the
// group of roles.
const (
	typographyGroup = "text"
	roleGroup       = "role"
)

// textSettings maps a text style's variable suffixes to the fields of a
// typography token, with how each is written and read.
var textSettings = []struct {
	suffix, field string
	write         func(css string) (any, bool)
	read          func(token any) (string, bool)
}{
	{"", "fontSize", dimensionToken, dimensionCSS},
	{"--line-height", "lineHeight", numberToken, numberCSS},
	{"--font-weight", "fontWeight", numberToken, fontWeightCSS},
	{"--letter-spacing", "letterSpacing", dimensionToken, dimensionCSS},
	{"--font-family", "fontFamily", fontFamilyToken, fontFamilyCSS},
}
