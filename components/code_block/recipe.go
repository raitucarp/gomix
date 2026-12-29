package code_block

// focusRing outlines a focused part in the palette's focus colour. The
// outline keeps the browser's default width, since this package's Outline
// variant takes the name of the outline width utility.
var focusRing = FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteFocusRing))

// recipe is the code block's default look. Token colours are semantic
// tokens, so the highlighting follows light and dark mode; highlighted
// lines take the palette's colours.
var recipe = NewRecipe("code-block",
	RecipeBase(
		RootStyle(Relative(), OverflowHidden(), TextColor(TokenFg)),
		PartStyle(partHeader,
			Flex(), ItemsCenter(), JustifyBetween(), Gap(2), Px(4), Py(1), MinH(10),
			BorderB(), BorderColor(TokenBorder),
		),
		PartStyle(partTitle, FontMedium(), TextColor(TokenFgMuted), Truncate()),
		PartStyle(partCopyTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(7), H(7), MsAuto(),
			RoundedMd(), BgTransparent(), TextColor(TokenFgMuted), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenBgMuted), TextColor(TokenFg)),
			focusRing,
			CssData(SelectorParam("floating"), Absolute(), CssTop(2), End(2), Z(1), BgColor(TokenBgPanel)),
		),
		PartStyle(partCopyIcon, In(SelectorParam("[data-copied]"), Hidden())),
		PartStyle(partCopiedIcon, Hidden(), TextColor(TokenFgSuccess), In(SelectorParam("[data-copied]"), Block())),
		// OverflowHidden repairs SrOnly, which sets overflow to an invalid value.
		PartStyle(partCopyStatus, SrOnly(), OverflowHidden()),
		PartStyle(partContent, M(0), Py(3), OverflowXAuto(), FontMono(), focusRing, OutlineOffset(Literal("-2px"))),
		PartStyle(partCode, Grid(), MinWBy(Percent(100)), WBy(Literal("max-content")), FontMono()),
		PartStyle(partLine,
			Px(4), MinHBy(Literal("1lh")), BorderS(Literal("2px")), BorderTransparent(),
			Has(SelectorParam("> .gomix-code-block__inserted"), BgColor(TokenBgSuccess)),
			Has(SelectorParam("> .gomix-code-block__deleted"), BgColor(TokenBgError)),
			CssData(SelectorParam("highlighted"), BgColor(TokenPaletteSubtle), BorderColor(TokenPaletteSolid)),
			// Lines carry only their class, so they follow the wrap option of
			// the content around them.
			In(SelectorParam(`[data-wrap="true"]`), WrapAnywhere()),
		),
		PartStyle(partLineNumber, InlineBlock(), MinWBy(Literal("2ch")), Me(4), TextEnd(), TextColor(TokenFgSubtle), SelectNone()),

		PartStyle(string(kindKeyword), TextColor(TokenFgError)),
		PartStyle(string(kindType), TextColor(TokenFgWarning)),
		PartStyle(string(kindFunction), TextColor(TokenFgInfo)),
		PartStyle(string(kindBuiltin), TextColor(TokenFgInfo)),
		PartStyle(string(kindConstant), TextColor(TokenFgInfo)),
		PartStyle(string(kindString), TextColor(TokenFgSuccess)),
		PartStyle(string(kindNumber), TextColor(TokenFgInfo)),
		PartStyle(string(kindComment), TextColor(TokenFgSubtle), Italic()),
		PartStyle(string(kindOperator), TextColor(TokenFgMuted)),
		PartStyle(string(kindPunctuation), TextColor(TokenFgMuted)),
		PartStyle(string(kindTag), TextColor(TokenFgError)),
		PartStyle(string(kindAttribute), TextColor(TokenFgWarning)),
		PartStyle(string(kindDeleted), TextColor(TokenFgError)),
		PartStyle(string(kindInserted), TextColor(TokenFgSuccess)),
		PartStyle(string(kindHeading), FontBold()),
		PartStyle(string(kindEmphasis), Italic()),
		PartStyle(string(kindStrong), FontBold()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(BgColor(TokenBgSubtle), Border(), BorderColor(TokenBorder), RoundedLg()),
	),
	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(BgColor(TokenBg), Border(), BorderColor(TokenBorder), RoundedLg()),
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
