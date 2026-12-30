package inline_edit

// hiddenWhileHidden keeps a part with the hidden attribute out of view,
// though the recipe gives it a display.
var hiddenWhileHidden = Is(SelectorParam("[hidden]"), Hidden())

// fieldLook is the look the input and the textarea share.
var fieldLook = []ApplyProp{
	WFull(), MinW(0), AppearanceNone(), RoundedSm(), BgTransparent(),
	Border(), BorderTransparent(), TextColor(TokenFg), OutlineNone(),
	Placeholder(TextColor(TokenFgSubtle)),
	Focus(BorderColor(TokenPaletteFocusRing), Shadow(focusRing)),
	StateInvalid(BorderColor(TokenBorderError)),
	Disabled(Opacity(Number(0.5)), CursorNotAllowed()),
	// FieldSizingContent writes its value to the cursor property, so the
	// declaration is spelled out until the utility is fixed.
	In(SelectorParam("[data-autoresize]"), CSSProperty("field-sizing", "content"), WAuto(), MinW(8)),
	hiddenWhileHidden,
}

// triggerLook is the look of the edit, submit and cancel buttons.
var triggerLook = []ApplyProp{
	InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(1), FlexNone(), Px(2),
	RoundedSm(), Border(), BorderColor(TokenBorder), BgColor(TokenBg),
	TextColor(TokenFg), FontMedium(), CursorPointer(), TransitionColors(),
	Hover(BgColor(TokenBgMuted)),
	FocusVisible(OutlineNone(), Shadow(focusRing)),
	CssData(SelectorParam("icon"), Px(0)),
	Disabled(Opacity(Number(0.5)), CursorNotAllowed()),
	hiddenWhileHidden,
}

// recipe is the inline edit's default look.
var recipe = NewRecipe("inline-edit",
	RecipeBase(
		RootStyle(Flex(), ItemsCenter(), Gap(2), WFull()),
		PartStyle(partPreview,
			InlineBlock(), Px(1), RoundedSm(), Border(), BorderTransparent(), CursorText(),
			TextColor(TokenFg), TransitionColors(), WhitespacePreWrap(), WrapBreakWord(),
			Hover(BgColor(TokenBgMuted)),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
			CssData(SelectorParam("placeholder-shown"), TextColor(TokenFgSubtle)),
			In(SelectorParam("[data-disabled], [data-readonly]"), CursorDefault(), Hover(BgTransparent())),
			In(SelectorParam("[data-disabled]"), Opacity(Number(0.5))),
			hiddenWhileHidden,
		),
		PartStyle(partInput, append(fieldLook, Px(1))...),
		PartStyle(partTextarea, append(fieldLook, Px(1), Py(1), ResizeY())...),
		PartStyle(partControl, InlineFlex(), ItemsCenter(), Gap(1), FlexNone()),
		PartStyle(partEditTrigger, triggerLook...),
		PartStyle(partSubmitTrigger, triggerLook...),
		PartStyle(partCancelTrigger, triggerLook...),
	),

	RecipeVariant(KeySize, string(SizeSm),
		RootStyle(TextSm()),
		PartStyle(partPreview, Py(1)), PartStyle(partInput, H(8)),
		PartStyle(partEditTrigger, H(8), MinW(8)), PartStyle(partSubmitTrigger, H(8), MinW(8)), PartStyle(partCancelTrigger, H(8), MinW(8)),
	),
	RecipeVariant(KeySize, string(SizeMd),
		RootStyle(TextBase()),
		PartStyle(partPreview, Py(1)), PartStyle(partInput, H(9)),
		PartStyle(partEditTrigger, H(9), MinW(9)), PartStyle(partSubmitTrigger, H(9), MinW(9)), PartStyle(partCancelTrigger, H(9), MinW(9)),
	),
	RecipeVariant(KeySize, string(SizeLg),
		RootStyle(TextLg()),
		PartStyle(partPreview, Py(1)), PartStyle(partInput, H(10)),
		PartStyle(partEditTrigger, H(10), MinW(10)), PartStyle(partSubmitTrigger, H(10), MinW(10)), PartStyle(partCancelTrigger, H(10), MinW(10)),
	),

	RecipeDefault(KeySize, string(SizeMd)),
)
