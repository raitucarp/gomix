package drawer

// recipe is the drawer's default look. Apps can extend it.
//
// The positioner is the dialog element, pinned to an edge; the content
// part inside it is the panel.
var recipe = NewRecipe("drawer",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger, buttonLook()...),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(0), M(0), BgTransparent(), TextColor(TokenInk), OverflowVisible(),
			MaxWNone(), MaxHNone(),
			Open(Flex(), FlexCol()),
			Backdrop(BgTransparent()),
			CssData(SelectorParam("backdrop"), Backdrop(BgColor(TokenSurfaceScrim))),
			// The slide comes from the placement variants; the fade keeps
			// the opening visible where the slide does not apply.
			Transition(), Duration(250), EaseOut(),
			Open(Opacity(Number(1))),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), Flex(), FlexCol(), WFull(), HFull(), MinH(0),
			BgColor(TokenSurfaceCard), ShadowLg(),
		),
		PartStyle(partHeader, Flex(), FlexCol(), Gap(1), Px(6), Pt(6), Pb(4), Pe(12)),
		PartStyle(partTitle, M(0), TextLg(), FontSemibold(), TextColor(TokenInk)),
		PartStyle(partDescription, M(0), TextSm(), TextColor(TokenInkSoft)),
		PartStyle(partBody, Px(6), Pb(6), FlexAuto(), MinH(0), OverflowYAuto()),
		PartStyle(partFooter, Flex(), ItemsCenter(), JustifyEnd(), Gap(3), Px(6), Py(4), BorderT(), BorderColor(TokenEdgeFaint)),
		PartStyle(partCloseTrigger,
			Absolute(), CssTop(3), End(3), InlineFlex(), ItemsCenter(), JustifyCenter(), W(8), H(8),
			Border(Number(0)), RoundedMd(), BgTransparent(), TextColor(TokenInkSoft), CursorPointer(),
			Hover(BgColor(TokenSurfaceSoft), TextColor(TokenInk)),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partActionTrigger, buttonLook()...),
		PartStyle(partActionTrigger, CssData(SelectorParam("variant=solid"),
			BgColor(TokenPaletteFill), BorderColor(TokenPaletteFill), TextColor(TokenPaletteOnFill),
			Hover(BgColor(TokenPaletteFillHover)),
		)),
	),

	RecipeVariant(keyPlacement, string(PlacementStart),
		PartStyle(partPositioner, InsetY(0), Start(0), EndAuto(), HFull(), WFull(),
			Starting(Open(NegTranslateXFull()))),
	),
	RecipeVariant(keyPlacement, string(PlacementEnd),
		PartStyle(partPositioner, InsetY(0), End(0), StartAuto(), HFull(), WFull(),
			Starting(Open(TranslateXFull()))),
	),
	RecipeVariant(keyPlacement, string(PlacementTop),
		PartStyle(partPositioner, InsetX(0), CssTop(0), BottomAuto(), WFull(), HAuto(),
			Starting(Open(NegTranslateYFull()))),
	),
	RecipeVariant(keyPlacement, string(PlacementBottom),
		PartStyle(partPositioner, InsetX(0), CssBottom(0), TopAuto(), WFull(), HAuto(),
			Starting(Open(TranslateYFull()))),
	),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partPositioner, MaxWXs())),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partPositioner, MaxWMd())),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partPositioner, MaxWLg())),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partPositioner, MaxW2xl())),
	RecipeVariant(KeySize, string(SizeXl), PartStyle(partPositioner, MaxW4xl())),
	RecipeVariant(KeySize, string(SizeFull), PartStyle(partPositioner, WFull(), HFull(), MaxWNone())),

	// A drawer on the top or bottom edge spans the viewport's width.
	RecipeCompound(map[VariantKey]string{keyPlacement: string(PlacementTop)}, PartStyle(partPositioner, MaxWNone())),
	RecipeCompound(map[VariantKey]string{keyPlacement: string(PlacementBottom)}, PartStyle(partPositioner, MaxWNone())),

	dockVariant(DockSm, Sm),
	dockVariant(DockMd, Md),
	dockVariant(DockLg, Lg),
	dockVariant(DockXl, Xl),
	dockVariant(Dock2xl, TwoXl),

	RecipeDefault(keyPlacement, string(PlacementEnd)),
	RecipeDefault(KeySize, string(SizeXs)),
)

// buttonLook is how the trigger and the action triggers look: an outlined
// button.
func buttonLook() []ApplyProp {
	return []ApplyProp{
		InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(10), Px(4),
		Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface), TextColor(TokenInk),
		TextSm(), FontMedium(), CursorPointer(), SelectNone(), WhitespaceNowrap(),
		Hover(BgColor(TokenSurfaceSoft)),
		FocusVisible(OutlineColor(TokenPaletteHalo)),
	}
}
