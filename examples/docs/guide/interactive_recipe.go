package guide

// The parts of the controls the interactivity and htmx guides' examples
// are built from.
const (
	interactiveButton  = "button"
	interactiveReadout = "readout"
	interactivePanel   = "panel"
	interactiveField   = "field"
	interactiveItem    = "item"
)

// interactiveRecipe styles the examples' rows, buttons, readouts, fields
// and panels. States a script sets (expanded, disabled) restyle a part
// with CSS the page already has; so does content htmx swaps in.
var interactiveRecipe = NewRecipe("guide-interactive",
	RecipeBase(
		RootStyle(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3)),
		PartStyle(interactiveButton,
			InlineFlex(), ItemsCenter(), Gap(2), Px(3), Py(2), RoundedMd(),
			TextSm(), FontMedium(), CursorPointer(),
			BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
			Hover(BgColor(TokenPaletteSurfaceStrong), TextColor(TokenPaletteInk)),
			StateExpanded(BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk)),
			StateDisabled(BgColor(TokenSurfaceTint), TextColor(TokenInkSoft), CursorDefault()),
		),
		PartStyle(interactiveReadout,
			Px(3), Py(2), RoundedMd(), FontMono(), TextSm(),
			BgColor(TokenSurfaceSoft), Border(), BorderColor(TokenEdge),
		),
		PartStyle(interactivePanel,
			WFull(), Px(4), Py(3), RoundedMd(), TextSm(),
			Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceCard),
		),
		PartStyle(interactiveField,
			Px(3), Py(2), RoundedMd(), TextSm(),
			Border(), BorderColor(TokenEdge), BgColor(TokenSurfaceCard),
		),
		PartStyle(interactiveItem,
			Px(3), Py(2), TextSm(), BorderB(), BorderColor(TokenEdge),
		),
	),
)

// controls lays controls out side by side.
func controls(children ...IsElement) *HtmlElement {
	return interactiveRecipe.Part(Div(children...).Element(), RootPart)
}

// actionButton is an example's button.
func actionButton(label string) *HtmlElement {
	return interactiveRecipe.Part(Button(Text(label)).Element(), interactiveButton)
}

// readout shows a value a script fills in.
func readout(placeholder string) *HtmlElement {
	return interactiveRecipe.Part(Span(Text(placeholder)).Element(), interactiveReadout)
}

// textField is a text field with a placeholder.
func textField(placeholder string) *HtmlElement {
	return interactiveRecipe.Part(HtmlInput().Placeholder(placeholder).Element(), interactiveField)
}

// exampleBox is a panel of content.
func exampleBox(children ...IsElement) *HtmlElement {
	return interactiveRecipe.Part(Div(children...).Element(), interactivePanel)
}
