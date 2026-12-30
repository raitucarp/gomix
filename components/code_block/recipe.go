package code_block

// focusRing outlines a focused part in the palette's focus colour. The
// outline keeps the browser's default width, since this package's Outline
// variant takes the name of the outline width utility.
var focusRing = FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteHalo))

// recipe is the code block's default look. Token colours are semantic
// tokens, so the highlighting follows light and dark mode; highlighted
// lines take the palette's colours.
var recipe = NewRecipe("code-block",
	RecipeBase(
		RootStyle(Relative(), OverflowHidden(), TextColor(TokenInk)),
		PartStyle(partHeader,
			Flex(), ItemsCenter(), JustifyBetween(), Gap(2), Px(4), Py(1), MinH(10),
			BorderB(), BorderColor(TokenEdge),
		),
		PartStyle(partTitle, FontMedium(), TextColor(TokenInkSoft), Truncate()),
		PartStyle(partCopyTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(7), H(7), MsAuto(),
			RoundedMd(), BgTransparent(), TextColor(TokenInkSoft), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenSurfaceTint), TextColor(TokenInk)),
			focusRing,
			CssData(SelectorParam("floating"), Absolute(), CssTop(2), End(2), Z(1), BgColor(TokenSurfaceCard)),
		),
		PartStyle(partCopyIcon, In(SelectorParam("[data-copied]"), Hidden())),
		PartStyle(partCopiedIcon, Hidden(), TextColor(TokenInkSuccess), In(SelectorParam("[data-copied]"), Block())),
		// OverflowHidden repairs SrOnly, which sets overflow to an invalid value.
		PartStyle(partCopyStatus, SrOnly(), OverflowHidden()),
		PartStyle(partContent, M(0), Py(3), OverflowXAuto(), FontMono(), focusRing, OutlineOffset(Literal("-2px"))),
		PartStyle(partCode, Grid(), MinWBy(Percent(100)), WBy(Literal("max-content")), FontMono()),
		PartStyle(partLine,
			Px(4), MinHBy(Literal("1lh")), BorderS(Literal("2px")), BorderTransparent(),
			Has(SelectorParam("> .gomix-code-block__inserted"), BgColor(TokenSurfaceSuccess)),
			Has(SelectorParam("> .gomix-code-block__deleted"), BgColor(TokenSurfaceError)),
			CssData(SelectorParam("highlighted"), BgColor(TokenPaletteSurfaceSoft), BorderColor(TokenPaletteFill)),
			// Lines carry only their class, so they follow the wrap option of
			// the content around them.
			In(SelectorParam(`[data-wrap="true"]`), WrapAnywhere()),
		),
		PartStyle(partLineNumber, InlineBlock(), MinWBy(Literal("2ch")), Me(4), TextEnd(), TextColor(TokenInkFaint), SelectNone()),

		PartStyle(string(kindKeyword), TextColor(TokenInkError)),
		PartStyle(string(kindType), TextColor(TokenInkWarning)),
		PartStyle(string(kindFunction), TextColor(TokenInkInfo)),
		PartStyle(string(kindBuiltin), TextColor(TokenInkInfo)),
		PartStyle(string(kindConstant), TextColor(TokenInkInfo)),
		PartStyle(string(kindString), TextColor(TokenInkSuccess)),
		PartStyle(string(kindNumber), TextColor(TokenInkInfo)),
		PartStyle(string(kindComment), TextColor(TokenInkFaint), Italic()),
		PartStyle(string(kindOperator), TextColor(TokenInkSoft)),
		PartStyle(string(kindPunctuation), TextColor(TokenInkSoft)),
		PartStyle(string(kindTag), TextColor(TokenInkError)),
		PartStyle(string(kindAttribute), TextColor(TokenInkWarning)),
		PartStyle(string(kindDeleted), TextColor(TokenInkError)),
		PartStyle(string(kindInserted), TextColor(TokenInkSuccess)),
		PartStyle(string(kindHeading), FontBold()),
		PartStyle(string(kindEmphasis), Italic()),
		PartStyle(string(kindStrong), FontBold()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenSurfaceSoft), Border(), BorderColor(TokenEdge), RoundedLg()),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(BgColor(TokenSurface), Border(), BorderColor(TokenEdge), RoundedLg()),
	),
	RecipeVariant(KeyVariant, string(Plain)),

	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partHeader, TextXs()),
		PartStyle(partContent, TextXs(), LeadingBy(Number(1.7))),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partHeader, TextSm()),
		PartStyle(partContent, TextSm(), LeadingBy(Number(1.7))),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partHeader, TextSm()),
		PartStyle(partContent, TextBase(), LeadingBy(Number(1.7))),
	),

	RecipeVariant(keyWrap, "true",
		PartStyle(partContent, WhitespacePreWrap()),
		PartStyle(partCode, WBy(Percent(100))),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(KeySize, string(SizeMd)),
)
