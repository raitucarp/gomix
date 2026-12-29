package rating

// The selectors that fill the stars. Items are the radios' labels, in
// order, so an item is filled when it or an item after it is checked, and,
// while the pointer is over an editable rating, when it or an item after it
// is under the pointer. The hover selectors are more specific than the
// checked ones, so the preview wins.
var (
	checkedOrBeforeChecked = SelectorParam(":has(:checked), :has(~ * :checked)")
	inHoveredRating        = SelectorParam(".gomix-rating:hover:not([data-readonly], [data-disabled]) *")
	hoveredOrBeforeHovered = SelectorParam(".gomix-rating:hover:not([data-readonly], [data-disabled]) :hover, .gomix-rating:hover:not([data-readonly], [data-disabled]) :has(~ :hover)")
)

// recipe is the rating's default look.
var recipe = NewRecipe("rating",
	RecipeBase(
		RootStyle(
			InlineFlex(), ItemsCenter(), LeadingNone(),
			CssData(SelectorParam("disabled"), Opacity(Number(0.5))),
		),
		PartStyle(partItem,
			Relative(), InlineFlex(), FlexNone(), CursorPointer(),
			TextColor(TokenBgEmphasized), TransitionColors(),
			Not(SelectorParam(":last-child, [data-half=start]"), MeBy(ValueEm(0.125))),
			Is(checkedOrBeforeChecked, TextColor(TokenPaletteSolid)),
			Is(inHoveredRating, TextColor(TokenBgEmphasized)),
			Is(hoveredOrBeforeHovered, TextColor(TokenPaletteSolid)),
			Has(SelectorParam(":focus-visible"), OutlineSolid(), Outline(ValuePx(2.0)), OutlineColor(TokenPaletteFocusRing), RoundedSm()),
			CssData(SelectorParam("half"), WBy(ValueEm(0.5)), OverflowHidden()),
			In(SelectorParam("[data-readonly], [data-disabled]"), CursorDefault()),
		),
		PartStyle(partInput, SrOnly(), OverflowHidden()), // SrOnly alone emits overflow:overflow
		PartStyle(partIndicator,
			FlexNone(), FillCurrent(),
			In(SelectorParam("[data-half=end]"), MsBy(ValueEm(-0.5))),
		),
	),

	RecipeVariant(KeySize, string(SizeXs), RootStyle(TextSm())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextBase())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextXl())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(Text2xl())),

	RecipeDefault(KeySize, string(SizeMd)),
)
