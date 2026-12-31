package value

import "fmt"

// LightDarkColorValue is a light-dark() colour: one colour while the
// element's colour scheme is light, another while it is dark.
type LightDarkColorValue struct {
	light, dark Value
}

// LightDarkColor is light while the element's colour scheme is light and
// dark while it is dark. It follows the color-scheme property, so a page
// that lets its reader pick a scheme switches it too.
func LightDarkColor(light Value, dark Value) *LightDarkColorValue {
	return &LightDarkColorValue{light: light, dark: dark}
}

func (color *LightDarkColorValue) Value() string {
	return fmt.Sprintf("light-dark(%s, %s)", color.light.Value(), color.dark.Value())
}
