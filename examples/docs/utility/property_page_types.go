package utility

// utilityCall is one call of a utility a property page shows: its source
// and the same call, compiled.
type utilityCall struct {
	Source string
	Make   func() ApplyProp
}

// colourScale is a colour utility for one colour scale, such as BgBlue,
// which takes a step of the scale, from 25 to 950 (50 to 950 for the
// Tailwind CSS palettes).
type colourScale struct {
	Name string
	Make func(step int) ApplyProp
}

// propertyExample is one example of a property page: its source, the
// element it makes, and the utilities of the element it styles.
type propertyExample struct {
	Name   string
	Source string
	Make   func() *HtmlElement
	Styles func() []ApplyProp
}
