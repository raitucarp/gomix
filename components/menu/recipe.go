package menu

// recipe is the menu's default look. Apps can extend it.
//
// Each list's positioner is the popover element, with padding that keeps
// the panel clear of its trigger; the content part inside it is the
// panel.
var recipe = NewRecipe("menu",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(10), Px(4),
			Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface), TextColor(TokenInk),
			TextSm(), FontMedium(), CursorPointer(), SelectNone(), WhitespaceNowrap(),
			Hover(BgColor(TokenSurfaceSoft)),
			FocusVisible(OutlineColor(TokenPaletteHalo)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(1), BgTransparent(), TextColor(TokenInk), OverflowVisible(), InsetAuto(),
			TransitionOpacity(), Duration(100),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Flex(), FlexCol(), MinW(40), CssP(1),
			BgColor(TokenSurfaceCard), Border(), BorderColor(TokenEdge), RoundedMd(), ShadowLg(),
		),
		PartStyle(partItem, itemLook()...),
		PartStyle(partTriggerItem, itemLook()...),
		PartStyle(partItem,
			CssData(SelectorParam("danger"), TextColor(TokenInkError), Focus(BgColor(TokenSurfaceError), TextColor(TokenInkError))),
		),
		PartStyle(partItemCommand, MsAuto(), Ps(4), TextXs(), TextColor(TokenInkSoft), TrackingWide()),
		PartStyle(partItemIndicator,
			InlineFlex(), ItemsCenter(), JustifyCenter(), W(4), H(4), FlexNone(), Invisible(),
			In(SelectorParam("[data-scope=menu][aria-checked=true]"), Visible()),
		),
		PartStyle(partTriggerItem, Open(BgColor(TokenSurfaceTint))),
		PartStyle(partItemGroup, Flex(), FlexCol()),
		PartStyle(partRadioItemGroup, Flex(), FlexCol()),
		PartStyle(partItemGroupLabel, Px(2), Py(2), TextXs(), FontSemibold(), TextColor(TokenInkSoft)),
		PartStyle(partSeparator, H(0), My(1), Border(Number(0)), BorderT(), BorderColor(TokenEdgeFaint)),
		PartStyle(partSubmenu, Contents()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partItem, Focus(BgColor(TokenSurfaceTint))),
		PartStyle(partTriggerItem, Focus(BgColor(TokenSurfaceTint))),
	),
	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partItem, Focus(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill))),
		PartStyle(partTriggerItem, Focus(BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill))),
	),

	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partItem, MinH(7), Py(1), TextXs()),
		PartStyle(partTriggerItem, MinH(7), Py(1), TextXs()),
	),
	RecipeVariant(KeySize, string(SizeMd),
		PartStyle(partItem, MinH(8), Py(2), TextSm()),
		PartStyle(partTriggerItem, MinH(8), Py(2), TextSm()),
	),

	RecipeDefault(KeyVariant, string(Subtle)),
	RecipeDefault(KeySize, string(SizeMd)),
)

// itemLook is how every kind of item looks.
func itemLook() []ApplyProp {
	return []ApplyProp{
		Flex(), ItemsCenter(), Gap(2), WFull(), Px(2), RoundedSm(),
		Border(Number(0)), BgTransparent(), TextColor(TokenInk), TextStart(), NoUnderline(),
		CursorPointer(), SelectNone(), OutlineNone(),
		StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
	}
}
