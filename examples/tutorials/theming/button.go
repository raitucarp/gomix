package theming

// ButtonVariant is how strongly a button stands out.
type ButtonVariant string

const (
	ButtonSolid   ButtonVariant = "solid"
	ButtonOutline ButtonVariant = "outline"
	ButtonGhost   ButtonVariant = "ghost"
)

// buttonRecipe is the look of the app's buttons. Colours are palette
// tokens, so one recipe serves every palette; the corner radius and the
// shadow are Open Props tokens.
var buttonRecipe = NewRecipe("tide-button",
	RecipeBase(RootStyle(
		InlineFlex(), ItemsCenter(), Gap(2), Px(4), Py(2),
		Rounded(OpenPropsRadius2), FontSemibold(), TextSm(), CursorPointer(),
		FocusVisible(OutlineColor(TokenPaletteHalo)),
	)),
	RecipeVariant(KeyVariant, string(ButtonSolid), RootStyle(
		BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill), Shadow(OpenPropsShadow2),
		Hover(BgColor(TokenPaletteFillHover)),
	)),
	RecipeVariant(KeyVariant, string(ButtonOutline), RootStyle(
		Border(), BorderColor(TokenPaletteEdge), TextColor(TokenPaletteInk),
		Hover(BgColor(TokenPaletteSurfaceSoft)),
	)),
	RecipeVariant(KeyVariant, string(ButtonGhost), RootStyle(
		TextColor(TokenPaletteInk),
		Hover(BgColor(TokenPaletteSurfaceTint)),
	)),
	RecipeDefault(KeyVariant, string(ButtonSolid)),
)

// ActionButton is a button in the app's style.
func ActionButton(label string, variant ButtonVariant) *HtmlElement {
	button := Button(Text(label)).Type(ButtonTypeButton).Element()
	buttonRecipe.Part(button, RootPart)
	buttonRecipe.Set(button, KeyVariant, string(variant))
	return button
}
