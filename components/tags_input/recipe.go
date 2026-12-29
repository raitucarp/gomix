package tags_input

// hiddenUntilScripted keeps a part that needs the behaviour script hidden
// while it carries the hidden attribute, which the script removes.
var hiddenUntilScripted = Is(SelectorParam("[hidden]"), Hidden())

// focusedControl is the control while its text box has focus.
var focusedControl = SelectorParam(":focus-within")

// invalidControl and focusedInvalidControl are the control of an invalid
// tags input, spelled out so they outrank the plain and focused looks.
var (
	invalidControl        = SelectorParam(".gomix-tags-input[data-invalid] > *")
	focusedInvalidControl = SelectorParam(".gomix-tags-input[data-invalid] > :focus-within")
)

// recipe is the tags input's default look.
var recipe = NewRecipe("tags-input",
	RecipeBase(
		RootStyle(Grid(), WFull(), CssData(SelectorParam("disabled"), Opacity(Number(0.5)))),
		PartStyle(partControl,
			Flex(), FlexWrap(), ItemsCenter(), Gap(1), WFull(), MinW(0),
			RoundedMd(), CursorText(), TransitionColors(),
			In(SelectorParam("[data-disabled]"), CursorNotAllowed()),
		),
		PartStyle(partItem,
			InlineFlex(), ItemsCenter(), Gap(1), MaxWFull(), RoundedSm(),
			BgColor(TokenPaletteSubtle), TextColor(TokenPaletteFg), FontMedium(),
			CssData(SelectorParam("highlighted"), BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
		),
		PartStyle(partItemText, Truncate()),
		PartStyle(partItemValue, Hidden()),
		PartStyle(partDeleteTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), RoundedSm(),
			BgTransparent(), Border(Number(0)), CssP(0), TextColor(Literal("inherit")),
			Opacity(Number(0.7)), CursorPointer(),
			Hover(Opacity(Number(1))),
			Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
			hiddenUntilScripted,
		),
		PartStyle(partInput,
			Grow(), MinW(20), AppearanceNone(), BgTransparent(), Border(Number(0)), CssP(0),
			TextColor(TokenFg), OutlineNone(),
			Placeholder(TextColor(TokenFgSubtle)),
			Disabled(CursorNotAllowed()),
		),
		PartStyle(partItemTemplate, Hidden()),
		PartStyle(partLiveRegion, SrOnly(), OverflowHidden()), // SrOnly alone emits overflow:overflow
	),

	RecipeVariant(KeySize, string(SizeXs),
		PartStyle(partControl, MinH(8), Px(1), Py(1), TextXs()),
		PartStyle(partItem, H(5), Px(1), TextXs()),
	),
	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partControl, MinH(9), Px(2), Py(1), TextSm()),
		PartStyle(partItem, H(6), Px(2), TextXs()),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partControl, MinH(10), Px(2), Py(1), TextSm()),
		PartStyle(partItem, H(6), Px(2), TextSm()),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partControl, MinH(11), Px(3), Py(2), TextBase()),
		PartStyle(partItem, H(7), Px(3), TextSm()),
	),

	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partControl,
			Border(), BorderColor(TokenBorder), BgColor(TokenBg),
			Is(focusedControl, BorderColor(TokenPaletteFocusRing), Shadow(focusRing)),
			Is(invalidControl, BorderColor(TokenBorderError)),
			Is(focusedInvalidControl, BorderColor(TokenBorderError), Shadow(errorRing)),
		),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partControl,
			Border(), BorderTransparent(), BgColor(TokenBgMuted),
			Is(focusedControl, BorderColor(TokenPaletteFocusRing), Shadow(focusRing)),
			Is(invalidControl, BorderColor(TokenBorderError)),
			Is(focusedInvalidControl, BorderColor(TokenBorderError), Shadow(errorRing)),
		),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		PartStyle(partControl,
			BorderB(), BorderColor(TokenBorder), RoundedNone(), Ps(0),
			Is(focusedControl, BorderColor(TokenPaletteFocusRing)),
			Is(invalidControl, BorderColor(TokenBorderError)),
		),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
