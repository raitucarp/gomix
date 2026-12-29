package floating_panel

// recipe is the floating panel's default look. Apps can extend it.
//
// The positioner is the popover element, placed and sized by the
// behaviour; the content part inside it is the panel.
var recipe = NewRecipe("floating-panel",
	RecipeBase(
		RootStyle(Contents()),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(10), Px(4),
			Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg), TextColor(TokenFg),
			TextSm(), FontMedium(), CursorPointer(), WhitespaceNowrap(),
			Hover(BgColor(TokenBgSubtle)),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
		),
		PartStyle(partPositioner,
			Border(Number(0)), CssP(0), M(0), InsetAuto(), BgTransparent(), TextColor(TokenFg),
			OverflowVisible(), MaxWNone(), MaxHNone(), W(80), H(64),
			TransitionOpacity(), Duration(150),
			Open(Opacity(Number(1))),
			Starting(Open(Opacity(Number(0)))),
		),
		PartStyle(partContent,
			Relative(), Flex(), FlexCol(), WFull(), HFull(), OverflowHidden(),
			BgColor(TokenBgPanel), Border(), BorderColor(TokenBorder), RoundedLg(), ShadowLg(),
			In(SelectorParam("[data-stage=maximized]"), RoundedNone()),
		),
		PartStyle(partHeader,
			Flex(), ItemsCenter(), Gap(2), Ps(3), Pe(1), Py(1), MinH(10), FlexNone(),
			BorderB(), BorderColor(TokenBorderSubtle), BgColor(TokenBgSubtle),
			CursorMove(), SelectNone(), TouchNone(),
			FocusVisible(OutlineColor(TokenPaletteFocusRing)),
			In(SelectorParam("[data-stage=maximized]"), CursorDefault()),
			In(SelectorParam("[data-stage=minimized]"), BorderB(Number(0))),
		),
		PartStyle(partTitle, FlexAuto(), TextSm(), FontSemibold(), Truncate()),
		PartStyle(partControl, Flex(), ItemsCenter(), Gap(1), FlexNone()),
		PartStyle(partStageTrigger, controlButtonLook()...),
		PartStyle(partStageTrigger, Is(SelectorParam("[hidden]"), Hidden())),
		PartStyle(partCloseTrigger, controlButtonLook()...),
		PartStyle(partBody,
			FlexAuto(), MinH(0), OverflowAuto(), CssP(4), TextSm(),
			In(SelectorParam("[data-stage=minimized]"), Hidden()),
		),
		PartStyle(partResizeTrigger,
			Absolute(), Z(10), TouchNone(),
			In(SelectorParam(":is([data-stage], [data-disable-resize])"), Hidden()),
		),
		PartStyle(partResizeTrigger, resizeTriggerPlacements()...),
	),

	RecipeVariant(KeySize, string(SizeSm),
		PartStyle(partBody, CssP(3), TextXs()),
		PartStyle(partTitle, TextXs()),
	),
	RecipeVariant(KeySize, string(SizeMd)),

	RecipeDefault(KeySize, string(SizeMd)),
)

// controlButtonLook is how the buttons in the header look.
func controlButtonLook() []ApplyProp {
	return []ApplyProp{
		InlineFlex(), ItemsCenter(), JustifyCenter(), W(7), H(7), RoundedMd(),
		Border(Number(0)), BgTransparent(), TextColor(TokenFgMuted), CursorPointer(),
		Hover(BgColor(TokenBgMuted), TextColor(TokenFg)),
		FocusVisible(OutlineColor(TokenPaletteFocusRing)),
	}
}

// resizeTriggerPlacements lays each resize trigger along its edge or on
// its corner.
func resizeTriggerPlacements() []ApplyProp {
	return []ApplyProp{
		CssData(SelectorParam("axis=top"), CssTop(-1), InsetX(2), H(2), CursorNsResize()),
		CssData(SelectorParam("axis=bottom"), CssBottom(-1), InsetX(2), H(2), CursorNsResize()),
		CssData(SelectorParam("axis=start"), Start(-1), InsetY(2), W(2), CursorEwResize()),
		CssData(SelectorParam("axis=end"), End(-1), InsetY(2), W(2), CursorEwResize()),
		CssData(SelectorParam("axis=top-start"), CssTop(-1), Start(-1), W(3), H(3), CursorNwseResize()),
		CssData(SelectorParam("axis=bottom-end"), CssBottom(-1), End(-1), W(3), H(3), CursorNwseResize()),
		CssData(SelectorParam("axis=top-end"), CssTop(-1), End(-1), W(3), H(3), CursorNeswResize()),
		CssData(SelectorParam("axis=bottom-start"), CssBottom(-1), Start(-1), W(3), H(3), CursorNeswResize()),
	}
}
