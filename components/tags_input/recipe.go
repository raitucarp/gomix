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
			BgColor(TokenPaletteSurfaceSoft), TextColor(TokenPaletteInk), FontMedium(),
			CssData(SelectorParam("highlighted"), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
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
			TextColor(TokenInk), OutlineNone(),
			Placeholder(TextColor(TokenInkFaint)),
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
			Border(), BorderColor(TokenEdge), BgColor(TokenSurface),
			Is(focusedControl, BorderColor(TokenPaletteHalo), Shadow(focusRing)),
			Is(invalidControl, BorderColor(TokenEdgeError)),
			Is(focusedInvalidControl, BorderColor(TokenEdgeError), Shadow(errorRing)),
		),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partControl,
			Border(), BorderTransparent(), BgColor(TokenSurfaceTint),
			Is(focusedControl, BorderColor(TokenPaletteHalo), Shadow(focusRing)),
			Is(invalidControl, BorderColor(TokenEdgeError)),
			Is(focusedInvalidControl, BorderColor(TokenEdgeError), Shadow(errorRing)),
		),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		PartStyle(partControl,
			BorderB(), BorderColor(TokenEdge), RoundedNone(), Ps(0),
			Is(focusedControl, BorderColor(TokenPaletteHalo)),
			Is(invalidControl, BorderColor(TokenEdgeError)),
		),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
