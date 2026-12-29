package clipboard

// copiedSelector matches an element inside a clipboard that has just
// copied its value.
const copiedSelector = ".gomix-clipboard[data-copied]"

// recipe is the clipboard's default look. Apps can extend it.
var recipe = NewRecipe("clipboard",
	RecipeBase(
		RootStyle(Flex(), FlexCol(), GapBy(Rem(0.375)), MaxWFull()),
		PartStyle(partLabel, TextSm(), FontMedium(), TextColor(TokenFg)),
		PartStyle(partControl, Flex(), ItemsCenter(), Gap(2)),
		PartStyle(partInput,
			FlexAuto(), MinW(0), WFull(), RoundedMd(), Border(), BorderColor(TokenBorder),
			BgColor(TokenBg), TextColor(TokenFg), FontMono(),
			FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteFocusRing), BorderColor(TokenPaletteFocusRing)),
		),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), SelfStart(), Gap(2), FlexNone(), RoundedMd(),
			Border(), BorderColor(TokenBorder), BgColor(TokenBg), TextColor(TokenFg),
			FontMedium(), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenBgMuted)),
			FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteFocusRing)),
			Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
			In(SelectorParam(copiedSelector), TextColor(TokenPaletteFg), BorderColor(TokenPaletteBorder)),
		),
		PartStyle(partIndicator,
			InlineFlex(), ItemsCenter(),
			DirectChildren(Is(SelectorParam("[data-copied-content]"), Hidden())),
			In(SelectorParam(copiedSelector),
				DirectChildren(Is(SelectorParam("[data-copied-content]"), InlineFlex())),
				DirectChildren(Is(SelectorParam("[data-copy-content]"), Hidden())),
			),
		),
		PartStyle(partValueText, FontMono(), WrapBreakWord()),
		PartStyle(partStatus, SrOnly()),
	),

	RecipeVariant(KeySize, string(SizeXs),
		PartStyle(partInput, H(8), Px(2), TextXs()),
		PartStyle(partTrigger, H(8), MinW(8), Px(2), TextXs()),
	),
	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partInput, H(9), PxBy(Rem(0.625)), TextSm()),
		PartStyle(partTrigger, H(9), MinW(9), PxBy(Rem(0.625)), TextSm()),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partInput, H(10), Px(3), TextSm()),
		PartStyle(partTrigger, H(10), MinW(10), Px(3), TextSm()),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partInput, H(11), Px(4), TextBase()),
		PartStyle(partTrigger, H(11), MinW(11), Px(4), TextBase()),
	),

	RecipeDefault(KeySize, string(SizeMd)),
)
