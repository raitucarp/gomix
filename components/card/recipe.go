package card

// recipe is the card's default look. Apps can extend it.
var recipe = NewRecipe("card",
	RecipeBase(
		RootStyle(
			Flex(), FlexCol(), Relative(), MinW(0), OverflowHidden(),
			RoundedXl(), TextColor(TokenInk), TextStart(), WrapBreakWord(),
		),
		PartStyle(partMedia, FlexNone(), OverflowHidden(),
			DirectChildren(Block(), WFull(), HFull(), ObjectCover()),
		),
		PartStyle(partContent, Flex(), FlexCol(), Grow(), MinW(0)),
		PartStyle(partHeader, Flex(), FlexCol(), GapBy(Rem(0.375))),
		PartStyle(partBody, Flex(), FlexCol(), Grow()),
		PartStyle(partFooter, Flex(), ItemsCenter(), Gap(2)),
		PartStyle(partTitle, M(0), FontSemibold()),
		PartStyle(partDescription, M(0), TextColor(TokenInkSoft), TextSm()),
	),

	RecipeVariant(KeyVariant, string(Elevated),
		RootStyle(BgColor(TokenSurfaceCard), ShadowMd()),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenSurfaceTint)),
	),

	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partHeader, Px(4), Pt(4)),
		PartStyle(partBody, CssP(4)),
		PartStyle(partFooter, Px(4), Pb(4), Is(SelectorParam(afterHeader), Pt(4))),
		PartStyle(partTitle, TextBase()),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partHeader, Px(6), Pt(6)),
		PartStyle(partBody, CssP(6)),
		PartStyle(partFooter, Px(6), Pb(6), Is(SelectorParam(afterHeader), Pt(6))),
		PartStyle(partTitle, TextLg()),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partHeader, Px(7), Pt(7)),
		PartStyle(partBody, CssP(7)),
		PartStyle(partFooter, Px(7), Pb(7), Is(SelectorParam(afterHeader), Pt(7))),
		PartStyle(partTitle, TextXl()),
	),

	RecipeVariant(KeyOrientation, string(OrientationVertical)),
	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		RootStyle(FlexRow()),
		PartStyle(partMedia, WFraction(0.4), MaxW(64)),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
	RecipeDefault(KeyOrientation, string(OrientationVertical)),
)

// afterHeader matches a part that comes straight after the card's header.
// The body's padding usually parts the header from the footer; a card
// with no body gives its footer that room instead, so the text never
// touches the actions.
const afterHeader = "[data-scope=card][data-part=header] + *"
