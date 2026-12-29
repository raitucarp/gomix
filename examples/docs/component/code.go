package component

func init() {
	Register(ComponentPage{
		Name:        "Code",
		Summary:     "A piece of code within text, such as a command or a function name.",
		AlsoKnownAs: []string{"Inline code"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicCode),
			Demonstrate("Variants", codeVariants),
			Demonstrate("Sizes", codeSizes),
			Demonstrate("Palettes", codePalettes),
			Demonstrate("Within text", codeWithinText),
		},
		Parts: []AnatomyPart{
			Anatomy("Code", "code", "The code. Inside a pre element it draws nothing of its own."),
		},
		Accessibility: []string{
			"Code is the native code element; screen readers read it as ordinary text.",
			"For several lines of code, use CodeBlock.",
		},
	})
}

func basicCode() IsComponent {
	return Code(Text("go generate ./..."))
}

func codeVariants() IsComponent {
	return Div(
		Code(Text("solid")).VariantSolid(),
		Code(Text("subtle")).VariantSubtle(),
		Code(Text("outline")).VariantOutline(),
		Code(Text("surface")).VariantSurface(),
		Code(Text("plain")).VariantPlain(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(4))
}

func codeSizes() IsComponent {
	return Div(
		Code(Text("ExtraSmall")).SizeExtraSmall(),
		Code(Text("Small")).SizeSmall(),
		Code(Text("Medium")).SizeMedium(),
		Code(Text("Large")).SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsCenter(), Gap(4))
}

func codePalettes() IsComponent {
	return Div(
		Code(Text("gray")).PaletteGray(),
		Code(Text("blue")).PaletteBlue(),
		Code(Text("green")).PaletteGreen(),
		Code(Text("orange")).PaletteOrange(),
		Code(Text("purple")).PalettePurple(),
		Code(Text("pink")).PalettePink(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(4))
}

func codeWithinText() IsComponent {
	return StyledText(
		Text("Call "),
		Code(Text("Recipe.Extend")).PaletteBlue(),
		Text(" to tune a component's look, then run "),
		Code(Text("go generate")).PaletteBlue(),
		Text(" to refresh the aliases."),
	)
}
