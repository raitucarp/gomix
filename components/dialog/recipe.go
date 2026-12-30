package dialog

// recipe is the dialog's default look. Apps can extend it.
//
// The positioner is the dialog element. With the scroll behaviour inside
// it is as wide as the panel and the browser places it, so a click on the
// backdrop is a click outside it. With outside it fills the viewport and
// scrolls, and the content part inside it is the panel.
var recipe = NewRecipe("dialog",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger, buttonLook()...),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(0), BgTransparent(), TextColor(TokenInk), OverflowVisible(), WFull(),
			Open(Flex(), FlexCol()),
			Backdrop(BgTransparent()),
			CssData(SelectorParam("backdrop"), Backdrop(BgColor(TokenSurfaceScrim))),
			TransitionOpacity(), Duration(200),
			Open(Opacity(Number(1))),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), Flex(), FlexCol(), WFull(), MinH(0), FlexAuto(),
			BgColor(TokenSurfaceCard), RoundedLg(), ShadowLg(),
		),
		PartStyle(partHeader, Flex(), FlexCol(), Gap(1), Px(6), Pt(6), Pb(4), Pe(12)),
		PartStyle(partTitle, M(0), TextLg(), FontSemibold(), TextColor(TokenInk)),
		PartStyle(partDescription, M(0), TextSm(), TextColor(TokenInkSoft)),
		PartStyle(partBody, Px(6), Pb(6), FlexAuto(), MinH(0), OverflowYAuto()),
		PartStyle(partFooter, Flex(), ItemsCenter(), JustifyEnd(), Gap(3), Px(6), Pb(6)),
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

	RecipeVariant(KeySize, string(SizeXs), panelWidth(MaxWSm())...),
	RecipeVariant(KeySize, string(SizeSm), panelWidth(MaxWMd())...),
	RecipeVariant(KeySize, string(SizeMd), panelWidth(MaxWLg())...),
	RecipeVariant(KeySize, string(SizeLg), panelWidth(MaxW2xl())...),
	RecipeVariant(KeySize, string(SizeXl), panelWidth(MaxW4xl())...),
	RecipeVariant(KeySize, string(SizeCover),
		PartStyle(partPositioner, Inset(10), M(0), WAuto(), HAuto(), MaxWNone(), MaxHNone()),
	),
	RecipeVariant(KeySize, string(SizeFull),
		PartStyle(partPositioner, Inset(0), M(0), WFull(), HFull(), MaxWNone(), MaxHNone()),
		PartStyle(partContent, RoundedNone()),
	),

	RecipeVariant(keyPlacement, string(PlacementCenter)),
	RecipeVariant(keyPlacement, string(PlacementTop)),

	RecipeVariant(keyScrollBehavior, string(ScrollBehaviorInside)),
	RecipeVariant(keyScrollBehavior, string(ScrollBehaviorOutside),
		PartStyle(partPositioner,
			Inset(0), M(0), WFull(), HFull(), MaxWNone(), MaxHNone(),
			OverflowYAuto(), Py(16), Px(4), ItemsCenter(),
		),
		PartStyle(partContent, FlexNone()),
		PartStyle(partBody, OverflowVisible()),
	),

	RecipeCompound(map[VariantKey]string{keyScrollBehavior: string(ScrollBehaviorInside), keyPlacement: string(PlacementTop)},
		PartStyle(partPositioner, Mt(16), MaxHBy(Calc(Subtract(Percent(100), Rem(8))))),
	),
	RecipeCompound(map[VariantKey]string{keyScrollBehavior: string(ScrollBehaviorInside), KeySize: string(SizeCover)},
		PartStyle(partPositioner, M(0), MaxHNone()),
	),
	RecipeCompound(map[VariantKey]string{keyScrollBehavior: string(ScrollBehaviorInside), KeySize: string(SizeFull)},
		PartStyle(partPositioner, M(0), MaxHNone()),
	),
	RecipeCompound(map[VariantKey]string{keyScrollBehavior: string(ScrollBehaviorOutside), keyPlacement: string(PlacementCenter)},
		PartStyle(partContent, MyAuto()),
	),

	RecipeDefault(KeySize, string(SizeMd)),
	RecipeDefault(keyPlacement, string(PlacementTop)),
	RecipeDefault(keyScrollBehavior, string(ScrollBehaviorInside)),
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

// panelWidth limits the panel to a width: the positioner when the body
// scrolls inside, the content when the overlay scrolls.
func panelWidth(width ApplyProp) []PartProps {
	return []PartProps{PartStyle(partPositioner, width), PartStyle(partContent, width)}
}
