package radio_card

// checkedItem selects a radio card whose radio is selected.
var checkedItem = SelectorParam(".gomix-radio-card__item:has(> :checked)")

// recipe is the radio card group's default look. Apps can extend it. The
// base styles are the outline variant, so a card drawn outside a group
// still looks right.
var recipe = NewRecipe("radio-card",
	RecipeBase(
		RootStyle(
			Flex(), FlexWrap(), Gap(3), ItemsStretch(),
			CssData(SelectorParam("orientation=vertical"), FlexCol()),
		),
		PartStyle(partItem,
			Relative(), Flex(), FlexCol(), Grow(), MinW(0), RoundedLg(), CursorPointer(), SelectNone(),
			Border(), BorderColor(TokenBorder), TextColor(TokenFg), TransitionColors(),
			Has(SelectorParam("> :checked"), BorderColor(TokenPaletteSolid), OutlineSolid(), OutlineWidth(1), OutlineColor(TokenPaletteSolid)),
			Has(SelectorParam("> :focus-visible"), OutlineSolid(), OutlineWidth(2), OutlineOffset(), OutlineColor(TokenPaletteFocusRing)),
			Has(SelectorParam("> :disabled"), Opacity(Number(0.5)), CursorNotAllowed()),
		),
		PartStyle(partInput, SrOnly()),
		PartStyle(partControl, Flex(), ItemsStart(), Gap(3), Grow()),
		PartStyle(partContent, Flex(), FlexCol(), Gap(1), Grow(), MinW(0)),
		PartStyle(partLabel, FontMedium()),
		PartStyle(partDescription, TextColor(TokenFgMuted)),
		PartStyle(partIndicator,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(5), H(5),
			Border(), Rounded(ValuePx(9999)), BorderColor(TokenBorderEmphasized), TransitionColors(),
			Is(SelectorParam("[hidden]"), Hidden()),
			In(checkedItem, BgColor(TokenPaletteSolid), BorderColor(TokenPaletteSolid), TextColor(TokenPaletteContrast)),
		),
		PartStyle(partDot,
			Hidden(), WFraction(0.4), HFraction(0.4), FillCurrent(),
			In(checkedItem, Block()),
		),
		PartStyle(partAddon, BorderT(), BorderColor(TokenBorder), TextColor(TokenFgMuted)),
	),

	RecipeVariant(KeyVariant, string(Outline)),
	RecipeVariant(KeyVariant, string(Surface),
		PartStyle(partItem, Has(SelectorParam("> :checked"), OutlineNone(), BgColor(TokenPaletteSubtle), BorderColor(TokenPaletteBorder))),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partItem, BgColor(TokenBgMuted), BorderColor(TokenBgMuted),
			Has(SelectorParam("> :checked"), OutlineNone(), BgColor(TokenPaletteMuted), BorderColor(TokenPaletteMuted)),
		),
		PartStyle(partIndicator, In(checkedItem, BgTransparent(), BorderColor(TokenPaletteFg), TextColor(TokenPaletteFg))),
		PartStyle(partAddon, BorderColor(TokenBorderSubtle)),
	),
	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partItem, Has(SelectorParam("> :checked"), OutlineNone(), BgColor(TokenPaletteSolid), BorderColor(TokenPaletteSolid), TextColor(TokenPaletteContrast))),
		PartStyle(partDescription, In(checkedItem, TextColor(TokenPaletteContrast), Opacity(Number(0.8)))),
		PartStyle(partAddon, In(checkedItem, TextColor(TokenPaletteContrast), BorderColor(TokenPaletteSolidHover))),
		PartStyle(partIndicator, In(checkedItem, BgTransparent(), BorderColor(TokenPaletteContrast), TextColor(TokenPaletteContrast))),
	),

	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partControl, CssP(3), TextSm()),
		PartStyle(partAddon, Px(3), Py(2), TextXs()),
		PartStyle(partIndicator, W(4), H(4)),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partControl, CssP(4), TextSm()),
		PartStyle(partAddon, Px(4), Py(2), TextSm()),
		PartStyle(partIndicator, W(5), H(5)),
	),
	RecipeVariant(KeySize, string(SizeLg),
		PartStyle(partControl, CssP(5), TextBase()),
		PartStyle(partAddon, Px(5), Py(3), TextSm()),
		PartStyle(partIndicator, W(6), H(6)),
	),

	// Invalid, after the variants so it wins over their border colour.
	RecipeCompound(map[VariantKey]string{},
		PartStyle(partItem, In(SelectorParam(".gomix-radio-card[aria-invalid=true]"), BorderColor(TokenBorderError))),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
