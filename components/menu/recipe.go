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
			Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg), TextColor(TokenFg),
			TextSm(), FontMedium(), CursorPointer(), SelectNone(), WhitespaceNowrap(),
			Hover(BgColor(TokenBgSubtle)),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(1), BgTransparent(), TextColor(TokenFg), OverflowVisible(), InsetAuto(),
			TransitionOpacity(), Duration(100),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Flex(), FlexCol(), MinW(40), CssP(1),
			BgColor(TokenBgPanel), Border(), BorderColor(TokenBorder), RoundedMd(), ShadowLg(),
		),
		PartStyle(partItem, itemLook()...),
		PartStyle(partTriggerItem, itemLook()...),
		PartStyle(partItem,
			CssData(SelectorParam("danger"), TextColor(TokenFgError), Focus(BgColor(TokenBgError), TextColor(TokenFgError))),
		),
		PartStyle(partItemCommand, MsAuto(), Ps(4), TextXs(), TextColor(TokenFgMuted), TrackingWide()),
		PartStyle(partItemIndicator,
			InlineFlex(), ItemsCenter(), JustifyCenter(), W(4), H(4), FlexNone(), Invisible(),
			In(SelectorParam("[aria-checked=true]"), Visible()),
		),
		PartStyle(partTriggerItem, Open(BgColor(TokenBgMuted))),
		PartStyle(partItemGroup, Flex(), FlexCol()),
		PartStyle(partRadioItemGroup, Flex(), FlexCol()),
		PartStyle(partItemGroupLabel, Px(2), Py(2), TextXs(), FontSemibold(), TextColor(TokenFgMuted)),
		PartStyle(partSeparator, H(0), My(1), Border(Number(0)), BorderT(), BorderColor(TokenBorderSubtle)),
		PartStyle(partSubmenu, Contents()),
	),

	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partItem, Focus(BgColor(TokenBgMuted))),
		PartStyle(partTriggerItem, Focus(BgColor(TokenBgMuted))),
	),
	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partItem, Focus(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast))),
		PartStyle(partTriggerItem, Focus(BgColor(TokenPaletteSolid), TextColor(TokenPaletteContrast))),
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
		Border(Number(0)), BgTransparent(), TextColor(TokenFg), TextStart(), NoUnderline(),
		CursorPointer(), SelectNone(), OutlineNone(),
		StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
	}
}
