package input

// recipe is the input's default look. Apps can extend it.
var recipe = NewRecipe("input", recipeOptions()...)

// sizeStyles are the height, padding and text size of each size.
var sizeStyles = map[Size][]ApplyProp{
	SizeXs: {H(8), Px(2), TextXs()},
	SizeSm: {H(9), Px(3), TextSm()},
	SizeMd: {H(10), Px(3), TextSm()},
	SizeLg: {H(11), Px(4), TextBase()},
	SizeXl: {H(12), Px(4), TextLg()},
}

// addonTextSizes are the addon text sizes that match each input size.
var addonTextSizes = map[Size]ApplyProp{
	SizeXs: TextXs(), SizeSm: TextSm(), SizeMd: TextSm(), SizeLg: TextBase(), SizeXl: TextLg(),
}

// groupSelector selects an input group whose input has data-<key>=value.
func groupSelector(key VariantKey, value string) ApplyProp {
	return SelectorParam(".gomix-input__group:has(.gomix-input[data-" + string(key) + `="` + value + `"])`)
}

// addonWhen styles the addons of groups whose input has data-<key>=value,
// so addons follow the look and size of their input.
func addonWhen(key VariantKey, value string, props ...ApplyProp) PartProps {
	return PartStyle(partAddon, In(append([]ApplyProp{groupSelector(key, value)}, props...)...))
}

func recipeOptions() []RecipeOption {
	options := []RecipeOption{
		RecipeBase(
			RootStyle(
				BoxBorder(), WFull(), MinW(0), Relative(), AppearanceNone(), RoundedMd(),
				TextColor(TokenFg), TransitionColors(),
				Placeholder(TextColor(TokenFgSubtle)),
				CssData(SelectorParam("attached-start"), RoundedSNone()),
				CssData(SelectorParam("attached-end"), RoundedENone()),
			),
			PartStyle(partGroup, Flex(), ItemsStretch(), WFull(), Relative(), Z(0)),
			PartStyle(partControl, Relative(), Flex(), ItemsCenter(), Grow(), MinW(0)),
			PartStyle(partStartElement,
				Absolute(), InsetY(0), Start(0), Z(2), Flex(), ItemsCenter(), JustifyCenter(),
				// Clicks go through to the input, unless the element holds a
				// button or a link.
				W(10), TextColor(TokenFgMuted),
				Is(SelectorParam(":not(:has(button, a))"), PointerEventsNone()),
			),
			PartStyle(partEndElement,
				Absolute(), InsetY(0), End(0), Z(2), Flex(), ItemsCenter(), JustifyCenter(),
				// Clicks go through to the input, unless the element holds a
				// button or a link.
				W(10), TextColor(TokenFgMuted),
				Is(SelectorParam(":not(:has(button, a))"), PointerEventsNone()),
			),
			PartStyle(partAddon,
				Flex(), ItemsCenter(), FlexNone(), Px(3), RoundedMd(), WhitespaceNowrap(),
				Border(), BorderColor(TokenBorder), BgColor(TokenBgMuted), TextColor(TokenFgMuted),
				CssData(SelectorParam("side=start"), RoundedENone(), BorderE(Number(0))),
				CssData(SelectorParam("side=end"), RoundedSNone(), BorderS(Number(0))),
			),
			addonWhen(KeyVariant, string(Subtle), BorderColor(TokenBgEmphasized), BgColor(TokenBgEmphasized)),
			addonWhen(KeyVariant, string(Flushed), BorderT(Number(0)), BorderX(Number(0)), BorderB(), BorderColor(TokenBorder), RoundedNone(), BgTransparent()),
		),
	}

	// Sizes come before variants, so the flushed variant's zero padding
	// wins over a size's padding.
	for _, size := range sizes {
		options = append(options,
			RecipeVariant(KeySize, string(size), RootStyle(sizeStyles[size]...)),
			RecipeBase(addonWhen(KeySize, string(size), addonTextSizes[size])),
		)
	}

	return append(options,
		RecipeVariant(KeyVariant, string(Outline),
			RootStyle(Border(), BorderColor(TokenBorder), BgTransparent()),
		),
		RecipeVariant(KeyVariant, string(Subtle),
			RootStyle(Border(), BorderColor(TokenBgMuted), BgColor(TokenBgMuted)),
		),
		RecipeVariant(KeyVariant, string(Flushed),
			RootStyle(
				BorderT(Number(0)), BorderX(Number(0)), BorderB(), BorderColor(TokenBorder), RoundedNone(), Px(0), BgTransparent(),
				FocusVisible(OutlineNone(), BorderColor(TokenPaletteFocusRing)),
			),
		),

		// States and room for start and end elements, applied after every
		// variant so they win over the variants' borders and padding.
		RecipeCompound(map[VariantKey]string{},
			RootStyle(
				FocusVisible(OutlineSolid(), OutlineWidth(1), OutlineColor(TokenPaletteFocusRing), BorderColor(TokenPaletteFocusRing), Z(1)),
				StateInvalid(BorderColor(TokenBorderError), FocusVisible(OutlineColor(TokenBorderError))),
				StateDisabled(Opacity(Number(0.5)), CursorNotAllowed()),
				CssData(SelectorParam("start-element"), Ps(10)),
				CssData(SelectorParam("end-element"), Pe(10)),
			),
		),

		RecipeDefault(KeyVariant, string(Outline)),
		RecipeDefault(KeySize, string(SizeMd)),
	)
}
