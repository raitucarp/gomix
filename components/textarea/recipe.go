package textarea

// recipe is the textarea's default look. Apps can extend it.
var recipe = NewRecipe("textarea",
	RecipeBase(
		RootStyle(
			Block(), BoxBorder(), WFull(), MinW(0), Relative(), AppearanceNone(), RoundedMd(),
			TextColor(TokenFg), TransitionColors(), ResizeY(),
			Placeholder(TextColor(TokenFgSubtle)),
			CssData(SelectorParam("resize=none"), ResizeNone()),
			CssData(SelectorParam("resize=vertical"), ResizeY()),
			CssData(SelectorParam("resize=horizontal"), ResizeX()),
			CssData(SelectorParam("resize=both"), Resize()),
			// The scripts fit the height wherever field-sizing is not applied.
			CssData(SelectorParam("autoresize"), FieldSizingContent(), MinH(16), ResizeNone()),
		),
	),

	// Sizes come before variants, so the flushed variant's zero padding
	// wins over a size's padding.
	RecipeVariant(KeySize, string(SizeXs), RootStyle(Px(2), Py(1), TextXs())),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(Px(3), Py(2), TextSm())),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(Px(3), Py(2), TextSm())),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(Px(4), Py(3), TextBase())),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(Px(4), Py(3), TextLg())),

	RecipeVariant(KeyVariant, string(Outline),
		RootStyle(Border(), BorderColor(TokenBorder), BgTransparent()),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(Border(), BorderColor(TokenBgMuted), BgColor(TokenBgMuted)),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		RootStyle(
			BorderT(Number(0)), BorderX(Number(0)), BorderB(), BorderColor(TokenBorder), RoundedNone(), Px(0), BgTransparent(),
			FocusVisible(OutlineNone(), BorderColor(TokenPaletteFocusRing)),
		),
	),

	// States, applied after every variant so they win over its border.
	RecipeCompound(map[VariantKey]string{},
		RootStyle(
			FocusVisible(OutlineSolid(), OutlineWidth(1), OutlineColor(TokenPaletteFocusRing), BorderColor(TokenPaletteFocusRing)),
			StateInvalid(BorderColor(TokenBorderError), FocusVisible(OutlineColor(TokenBorderError))),
			StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
		),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
