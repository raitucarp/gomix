package textarea

// recipe is the textarea's default look. Apps can extend it.
var recipe = NewRecipe("textarea",
	RecipeBase(
		RootStyle(
			Block(), BoxBorder(), WFull(), MinW(0), Relative(), AppearanceNone(), RoundedMd(),
			TextColor(TokenInk), TransitionColors(), ResizeY(),
			Placeholder(TextColor(TokenInkFaint)),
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
		RootStyle(Border(), BorderColor(TokenEdge), BgTransparent()),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		RootStyle(Border(), BorderColor(TokenSurfaceTint), BgColor(TokenSurfaceTint)),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		RootStyle(
			BorderT(Number(0)), BorderX(Number(0)), BorderB(), BorderColor(TokenEdge), RoundedNone(), Px(0), BgTransparent(),
			FocusVisible(OutlineNone(), BorderColor(TokenPaletteHalo)),
		),
	),

	// States, applied after every variant so they win over its border.
	RecipeCompound(map[VariantKey]string{},
		RootStyle(
			FocusVisible(OutlineSolid(), OutlineWidth(1), OutlineColor(TokenPaletteHalo), BorderColor(TokenPaletteHalo)),
			StateInvalid(BorderColor(TokenEdgeError), FocusVisible(OutlineColor(TokenEdgeError))),
			StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
		),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
