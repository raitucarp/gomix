package component

func init() {
	Register(ComponentPage{
		Name:        "ThemeScope",
		Summary:     "Part of a page with its own colour palette, or forced into the light or dark colour scheme.",
		AlsoKnownAs: []string{"Theme", "Color mode scope"},
		Examples: []Demonstration{
			Demonstrate("Dark", darkThemeScope),
			Demonstrate("Light", lightThemeScope),
			Demonstrate("Palette", paletteThemeScope),
			Demonstrate("Palette and scheme", paletteAndSchemeThemeScope),
			Demonstrate("Nested", nestedThemeScope),
			Demonstrate("Transparent", transparentThemeScope),
		},
		Parts: []AnatomyPart{
			Anatomy("ThemeScope", "div", "Sets the colour scheme and palette for everything inside, with the scheme's page colours."),
		},
		Accessibility: []string{
			"The scheme's semantic tokens keep their contrast, so text inside a forced scheme stays readable.",
			"Native controls follow the scope too, through color-scheme.",
		},
	})
}

func darkThemeScope() IsComponent {
	return ThemeScope(ThemeScopeSample("Always dark")).ColorSchemeDark()
}

func lightThemeScope() IsComponent {
	return ThemeScope(ThemeScopeSample("Always light")).ColorSchemeLight()
}

func paletteThemeScope() IsComponent {
	return SimpleGrid(
		ThemeScope(ThemeScopeSample("Teal")).PaletteTeal(),
		ThemeScope(ThemeScopeSample("Pink")).PalettePink(),
		ThemeScope(ThemeScopeSample("Orange")).PaletteOrange(),
	).Columns(3).Gap(3)
}

func paletteAndSchemeThemeScope() IsComponent {
	return ThemeScope(ThemeScopeSample("Dark and purple")).ColorSchemeDark().PalettePurple()
}

func nestedThemeScope() IsComponent {
	return ThemeScope(
		ThemeScopeSample("Dark outside"),
		ThemeScope(ThemeScopeSample("Light inside")).ColorSchemeLight(),
	).ColorSchemeDark()
}

func transparentThemeScope() IsComponent {
	return ThemeScope(ThemeScopeSample("Palette only, on the page background")).PaletteGreen().Transparent()
}

// ThemeScopeSample shows text, a border and palette colours for the
// scope to restyle.
func ThemeScopeSample(title string) IsComponent {
	return Stack(
		StyledText(Text(title)).AsStrong(),
		HStack(
			CheckboxIndicator().Checked(),
			CheckboxIndicator().Checked().VariantSubtle(),
			RadioIndicator().Checked(),
			NativeCheckbox().Checked(),
		).Gap(3),
	).Gap(3).Component().Px(4).Py(4).Border().BorderColor(TokenEdge).RoundedMd()
}
