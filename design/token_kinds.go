package design

import "github.com/raitucarp/gomix/theme"

// kindReaders read the value of each type of token as CSS: the format's
// types, and the ones tools such as Penpot add.
var kindReaders = map[string]func(token any) (string, bool){
	"color":        colorCSS,
	"dimension":    dimensionCSS,
	"number":       numberCSS,
	"fontWeight":   fontWeightCSS,
	"fontFamily":   fontFamilyCSS,
	"duration":     durationCSS,
	"cubicBezier":  cubicBezierCSS,
	"shadow":       shadowCSS,
	"strokeStyle":  textCSS,
	"border":       borderCSS,
	"transition":   transitionCSS,
	"gradient":     gradientCSS,
	"sizing":       pixelCSS,
	"spacing":      pixelCSS,
	"borderRadius": pixelCSS,
	"borderWidth":  pixelCSS,
	"fontSizes":    pixelCSS,
}

// kindNamespaces are the theme namespaces tokens of a type go in when no
// group of gomix's says otherwise.
var kindNamespaces = map[string]theme.Namespace{
	"color":        theme.Color,
	"fontFamily":   theme.Font,
	"fontWeight":   theme.FontWeight,
	"shadow":       theme.Shadow,
	"cubicBezier":  theme.Ease,
	"borderRadius": theme.Radius,
}
