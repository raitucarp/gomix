package number_input

// hiddenUntilScripted keeps a part that needs the behaviour script hidden
// while it carries the hidden attribute, which the script removes.
var hiddenUntilScripted = Is(SelectorParam("[hidden]"), Hidden())

// stepButton is the look both step buttons share.
var stepButton = []ApplyProp{
	Flex(), ItemsCenter(), JustifyCenter(), Grow(), MinH(0), SelectNone(),
	BgTransparent(), Border(Number(0)), TextColor(TokenFgMuted), CursorPointer(),
	TransitionColors(),
	Hover(BgColor(TokenBgMuted), TextColor(TokenFg)),
	Disabled(Opacity(Number(0.5)), CursorNotAllowed(), Hover(BgTransparent())),
	hiddenUntilScripted,
}

// recipe is the number input's default look.
var recipe = NewRecipe("number-input",
	RecipeBase(
		RootStyle(Relative(), Flex(), WFull()),
		PartStyle(partInput,
			Grow(), WFull(), MinW(0), AppearanceNone(), RoundedMd(), BgTransparent(),
			TextColor(TokenFg), OutlineNone(), TransitionColors(), TabularNums(),
			Placeholder(TextColor(TokenFgSubtle)),
			Disabled(Opacity(Number(0.5)), CursorNotAllowed()),
			StateInvalid(BorderColor(TokenBorderError)),
		),
		PartStyle(partControl,
			Absolute(), InsetY(0), End(0), Flex(), FlexCol(), W(6), M(0),
			BorderS(), BorderColor(TokenBorder), OverflowHidden(),
			Has(SelectorParam("> [hidden]"), Hidden()),
		),
		PartStyle(partIncrement, stepButton...),
		PartStyle(partDecrement, stepButton...),
	),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partInput, H(8), Px(2), TextXs()), RootStyle(TextXs())),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partInput, H(9), Px(3), TextSm()), RootStyle(TextSm())),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partInput, H(10), Px(3), TextSm()), RootStyle(TextSm())),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partInput, H(11), Px(4), TextBase()), RootStyle(TextBase())),

	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partInput,
			Border(), BorderColor(TokenBorder), BgColor(TokenBg),
			Focus(BorderColor(TokenPaletteFocusRing), Shadow(focusRing)),
			StateInvalid(Focus(BorderColor(TokenBorderError), Shadow(errorRing))),
		),
		PartStyle(partControl, My(1), Me(1), RoundedSm()),
	),
	RecipeVariant(KeyVariant, string(Subtle),
		PartStyle(partInput,
			Border(), BorderTransparent(), BgColor(TokenBgMuted),
			Focus(BorderColor(TokenPaletteFocusRing), Shadow(focusRing)),
			StateInvalid(Focus(BorderColor(TokenBorderError), Shadow(errorRing))),
		),
		PartStyle(partControl, BorderColor(TokenBorderEmphasized)),
	),
	RecipeVariant(KeyVariant, string(Flushed),
		PartStyle(partInput,
			BorderB(), BorderColor(TokenBorder), RoundedNone(), Ps(0),
			Focus(BorderColor(TokenPaletteFocusRing)),
		),
		PartStyle(partControl, BorderS(Number(0))),
	),

	RecipeVariant(keyLayout, string(Stacked),
		PartStyle(partInput, Pe(8)),
		PartStyle(partDecrement, BorderT(), BorderColor(TokenBorder)),
	),
	RecipeVariant(keyLayout, string(Stepper),
		RootStyle(ItemsCenter(), Gap(2)),
		PartStyle(partInput, TextCenter()),
		PartStyle(partIncrement, FlexNone(), Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg)),
		PartStyle(partDecrement, FlexNone(), Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg)),
	),
	stepperSize(SizeXs, 8),
	stepperSize(SizeSm, 9),
	stepperSize(SizeMd, 10),
	stepperSize(SizeLg, 11),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
	RecipeDefault(keyLayout, string(Stacked)),
)

// stepperSize makes a stepper's buttons squares as tall as the field.
func stepperSize(size Size, side int) RecipeOption {
	return RecipeCompound(map[VariantKey]string{keyLayout: string(Stepper), KeySize: string(size)},
		PartStyle(partIncrement, W(side), H(side)),
		PartStyle(partDecrement, W(side), H(side)),
	)
}
