package pagination

// recipe is the pagination's default look. Apps can extend it.
var recipe = NewRecipe("pagination",
	RecipeBase(
		PartStyle(partList, Flex(), FlexWrap(), ItemsCenter(), Gap(1), ListNone(), Ps(0), My(0)),
		PartStyle(partItem, controlStyle...),
		PartStyle(partPrevTrigger, controlStyle...),
		PartStyle(partNextTrigger, controlStyle...),
		PartStyle(partEllipsis, InlineFlex(), ItemsCenter(), JustifyCenter(), TextColor(TokenInkSoft)),
		// The behaviour shows either the page or the ellipsis of each slot.
		PartStyle(partItem, Is(SelectorParam("[hidden]"), Hidden())),
		PartStyle(partEllipsis, Is(SelectorParam("[hidden]"), Hidden())),
		PartStyle(partPageText, Px(2), TextColor(TokenInkSoft), WhitespaceNowrap()),
	),

	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partItem, StateCurrent(
			BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
			Hover(BgColor(TokenPaletteFillHover)),
		)),
	),
	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partItem, StateCurrent(BorderColor(TokenEdgeStrong), BgColor(TokenSurface))),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partItem, StateCurrent(
			BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk),
			Hover(BgColor(TokenPaletteSurfaceTint)),
		)),
	),

	RecipeVariant(KeySize, string(SizeSm), sizeStyle(8, 2, TextXs())...),
	RecipeVariant(KeySize, string(SizeMd), sizeStyle(10, 3, TextSm())...),
	RecipeVariant(KeySize, string(SizeLg), sizeStyle(11, 4, TextBase())...),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)

// controlStyle is the look of the page and previous and next controls.
var controlStyle = []ApplyProp{
	InlineFlex(), ItemsCenter(), JustifyCenter(), RoundedMd(),
	FontMedium(), TextColor(TokenInk), NoUnderline(), CursorPointer(), SelectNone(),
	BgTransparent(), Border(), BorderTransparent(),
	TransitionColors(), Duration(150),
	Hover(BgColor(TokenSurfaceTint)),
	FocusVisible(OutlineColor(TokenPaletteHalo)),
	StateDisabled(Opacity(Number(0.5)), PointerEventsNone()),
}

// sizeStyle sizes the controls: height and minimum width in spacing units,
// horizontal padding and text size.
func sizeStyle(height int, padding int, text ApplyProp) []PartProps {
	control := []ApplyProp{H(height), MinW(height), Px(padding), text}
	return []PartProps{
		PartStyle(partItem, control...),
		PartStyle(partPrevTrigger, control...),
		PartStyle(partNextTrigger, control...),
		PartStyle(partEllipsis, H(height), MinW(height), text),
		PartStyle(partPageText, text),
	}
}
