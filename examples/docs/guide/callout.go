package guide

// CalloutComponent is a callout: a short note set apart from the text
// around it, such as a tip or a warning.
type CalloutComponent struct {
	element *HtmlElement
}

// Callout renders a callout with a title and a body. It is a note to the
// reader (role note), and its icon is decoration, hidden from assistive
// technology.
func Callout(title string, body ...IsElement) *CalloutComponent {
	icon := LuInfo().Element()
	icon.AddAttribute("aria-hidden", "true")
	calloutRecipe.Part(icon, calloutIcon)

	heading := P(Text(title)).Element()
	calloutRecipe.Part(heading, calloutTitle)

	content := Div(body...).Element()
	calloutRecipe.Part(content, calloutBody)

	root := Div(icon, Div(heading, content)).Element().Role("note")
	calloutRecipe.Part(root, RootPart)
	return &CalloutComponent{element: root}
}

// Variant sets the callout's look.
func (callout *CalloutComponent) Variant(variant CalloutVariant) *CalloutComponent {
	calloutRecipe.Set(callout.element, KeyVariant, string(variant))
	return callout
}

// Size sets the callout's size.
func (callout *CalloutComponent) Size(size CalloutSize) *CalloutComponent {
	calloutRecipe.Set(callout.element, KeySize, string(size))
	return callout
}

// Palette sets the callout's colours.
func (callout *CalloutComponent) Palette(palette Palette) *CalloutComponent {
	SetPalette(callout.element, palette)
	return callout
}

// Element returns the callout's element.
func (callout *CalloutComponent) Element() *HtmlElement { return callout.element }

// Component returns the callout for utility styles.
func (callout *CalloutComponent) Component() *Comp { return &Comp{El: callout.element} }
