package addon

// The parts of the controls the addon examples are built from.
const (
	demoButton = "button"
	demoValue  = "value"
	demoPanel  = "panel"
	demoMarker = "marker"
	demoField  = "field"
)

// demoRecipe styles the examples' rows, buttons, values and panels: one
// CSS rule per part, however many examples use them. A state set by a
// script (pressed, expanded, selected, disabled) restyles a part without
// any CSS added to the page later.
var demoRecipe = NewRecipe("addon-demo",
	RecipeBase(
		RootStyle(CssFlex(), FlexWrap(), ItemsCenter(), Gap(3)),
		PartStyle(demoButton,
			InlineFlex(), ItemsCenter(), Gap(2), Px(3), Py(2), RoundedMd(),
			TextSm(), FontMedium(), CursorPointer(),
			BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast),
			Hover(BgColor(TokenPaletteEmphasized), TextColor(TokenPaletteFg)),
			StatePressed(BgColor(TokenPaletteSubtle), TextColor(TokenPaletteFg)),
			StateExpanded(BgColor(TokenPaletteSubtle), TextColor(TokenPaletteFg)),
			StateDisabled(BgColor(TokenBgMuted), TextColor(TokenFgMuted), CursorDefault()),
		),
		PartStyle(demoValue,
			Px(3), Py(2), RoundedMd(), FontMono(), TextSm(),
			BgColor(TokenBgSubtle), Border(), BorderColor(TokenBorder),
		),
		PartStyle(demoPanel,
			WFull(), Px(4), Py(3), RoundedMd(), TextSm(),
			Border(), BorderColor(TokenBorder), BgColor(TokenBgPanel),
			StateSelected(BorderColor(TokenPaletteSolid), BgColor(TokenPaletteSubtle)),
		),
		PartStyle(demoMarker, FontMono(), TextColor(TokenPaletteFg)),
		PartStyle(demoField,
			Px(3), Py(2), RoundedMd(), TextSm(),
			Border(), BorderColor(TokenBorder), BgColor(TokenBgPanel),
		),
	),
)

// row lays controls out side by side.
func row(children ...IsElement) *HtmlElement {
	return demoRecipe.Part(Div(children...).Element(), RootPart)
}

// labelledButton is a demo button with a label.
func labelledButton(label string) *HtmlElement {
	return demoRecipe.Part(Button(Text(label)).Element(), demoButton)
}

// readout shows a value a script fills in.
func readout(placeholder string) *HtmlElement {
	return demoRecipe.Part(Span(Text(placeholder)).Element(), demoValue)
}

// textField is a text field with a placeholder.
func textField(placeholder string) *HtmlElement {
	return demoRecipe.Part(HtmlInput().Placeholder(placeholder).Element(), demoField)
}

// panel is a box of content.
func panel(children ...IsElement) *HtmlElement {
	return demoRecipe.Part(Div(children...).Element(), demoPanel)
}
