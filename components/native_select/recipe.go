package native_select

// recipe is the native select's default look. Apps can extend it.
var recipe = NewRecipe("native-select",
	RecipeBase(
		RootStyle(
			Relative(), WFull(), Z(0),
			Has(SelectorParam(":disabled"), Opacity(Number(0.5))),
		),
		PartStyle(partField,
			BoxBorder(), WFull(), MinW(0), AppearanceNone(), RoundedMd(), CursorPointer(),
			TextColor(TokenFg), TransitionColors(), Border(), BorderTransparent(), BgTransparent(),
			Disabled(CursorNotAllowed()),
		),
		PartStyle(partIndicator,
			Absolute(), InsetY(0), MyAuto(), Z(1), PointerEventsNone(), TextColor(TokenFgMuted),
		),
	),

	// Sizes come before variants, so a variant's padding wins.
	RecipeVariant(KeySize, string(SizeXs), PartStyle(partField, H(8), Ps(2), Pe(7), TextXs()), PartStyle(partIndicator, End(2))),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partField, H(9), Ps(3), Pe(8), TextSm()), PartStyle(partIndicator, End(2))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partField, H(10), Ps(3), Pe(8), TextSm()), PartStyle(partIndicator, End(3))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partField, H(11), Ps(4), Pe(9), TextBase()), PartStyle(partIndicator, End(3))),
	RecipeVariant(KeySize, string(SizeXl), PartStyle(partField, H(12), Ps(4), Pe(10), TextLg()), PartStyle(partIndicator, End(4))),

	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partField, BorderColor(TokenBorder)),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partField, BorderColor(TokenBgMuted), BgColor(TokenBgMuted)),
	),
	RecipeVariant(KeyVariant, string(Plain)),
	RecipeVariant(KeyVariant, string(Ghost),
		PartStyle(partField, Hover(BgColor(TokenBgMuted))),
	),

	// States, after the variants so they win over their border.
	RecipeCompound(map[VariantKey]string{},
		PartStyle(partField,
			FocusVisible(OutlineSolid(), OutlineWidth(1), OutlineColor(TokenPaletteFocusRing), BorderColor(TokenPaletteFocusRing)),
			StateInvalid(BorderColor(TokenBorderError), FocusVisible(OutlineColor(TokenBorderError))),
			CssData(SelectorParam("placeholder"), Has(SelectorParam("option[value='']:checked"), TextColor(TokenFgSubtle))),
		),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
