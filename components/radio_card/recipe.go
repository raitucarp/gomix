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
			Border(), BorderColor(TokenEdge), TextColor(TokenInk), TransitionColors(),
			Has(SelectorParam("> :checked"), BorderColor(TokenPaletteFill), OutlineSolid(), OutlineWidth(1), OutlineColor(TokenPaletteFill)),
			Has(SelectorParam("> :focus-visible"), OutlineSolid(), OutlineWidth(2), OutlineOffset(), OutlineColor(TokenPaletteHalo)),
			Has(SelectorParam("> :disabled"), Opacity(Number(0.5)), CursorNotAllowed()),
		),
		PartStyle(partInput, SrOnly()),
		PartStyle(partControl, Flex(), ItemsStart(), Gap(3), Grow()),
		PartStyle(partContent, Flex(), FlexCol(), Gap(1), Grow(), MinW(0)),
		PartStyle(partLabel, FontMedium()),
		PartStyle(partDescription, TextColor(TokenInkSoft)),
		PartStyle(partIndicator,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(5), H(5),
			Border(), Rounded(ValuePx(9999)), BorderColor(TokenEdgeStrong), TransitionColors(),
			Is(SelectorParam("[hidden]"), Hidden()),
			In(checkedItem, BgColor(TokenPaletteFill), BorderColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
		),
		PartStyle(partDot,
			Hidden(), WFraction(0.4), HFraction(0.4), FillCurrent(),
			In(checkedItem, Block()),
		),
		PartStyle(partAddon, BorderT(), BorderColor(TokenEdge), TextColor(TokenInkSoft)),
	),

	RecipeVariant(KeyVariant, string(Outline)),
	RecipeVariant(KeyVariant, string(Surface),
		PartStyle(partItem, Has(SelectorParam("> :checked"), OutlineNone(), BgColor(TokenPaletteSurfaceSoft), BorderColor(TokenPaletteEdge))),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partItem, BgColor(TokenSurfaceTint), BorderColor(TokenSurfaceTint),
			Has(SelectorParam("> :checked"), OutlineNone(), BgColor(TokenPaletteSurfaceTint), BorderColor(TokenPaletteSurfaceTint)),
		),
		PartStyle(partIndicator, In(checkedItem, BgTransparent(), BorderColor(TokenPaletteInk), TextColor(TokenPaletteInk))),
		PartStyle(partAddon, BorderColor(TokenEdgeFaint)),
	),
	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partItem, Has(SelectorParam("> :checked"), OutlineNone(), BgColor(TokenPaletteFill), BorderColor(TokenPaletteFill), TextColor(TokenPaletteOnFill))),
		PartStyle(partDescription, In(checkedItem, TextColor(TokenPaletteOnFill), Opacity(Number(0.8)))),
		PartStyle(partAddon, In(checkedItem, TextColor(TokenPaletteOnFill), BorderColor(TokenPaletteFillHover))),
		PartStyle(partIndicator, In(checkedItem, BgTransparent(), BorderColor(TokenPaletteOnFill), TextColor(TokenPaletteOnFill))),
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
		PartStyle(partItem, In(SelectorParam(".gomix-radio-card[aria-invalid=true]"), BorderColor(TokenEdgeError))),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
)
