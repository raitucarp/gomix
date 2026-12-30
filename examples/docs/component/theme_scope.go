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
	return ThemeScope(themeScopeSample("Always dark")).ColorSchemeDark()
}

func lightThemeScope() IsComponent {
	return ThemeScope(themeScopeSample("Always light")).ColorSchemeLight()
}

func paletteThemeScope() IsComponent {
	return Div(
		ThemeScope(themeScopeSample("Teal")).PaletteTeal(),
		ThemeScope(themeScopeSample("Pink")).PalettePink(),
		ThemeScope(themeScopeSample("Orange")).PaletteOrange(),
	).Element().Style(CssGrid(), GridCols(3), Gap(3))
}

func paletteAndSchemeThemeScope() IsComponent {
	return ThemeScope(themeScopeSample("Dark and purple")).ColorSchemeDark().PalettePurple()
}

func nestedThemeScope() IsComponent {
	return ThemeScope(
		themeScopeSample("Dark outside"),
		ThemeScope(themeScopeSample("Light inside")).ColorSchemeLight(),
	).ColorSchemeDark()
}

func transparentThemeScope() IsComponent {
	return ThemeScope(themeScopeSample("Palette only, on the page background")).PaletteGreen().Transparent()
}

// themeScopeSample shows text, a border and palette colours for the
// scope to restyle.
func themeScopeSample(title string) IsComponent {
	return Div(
		Strong(Text(title)),
		Div(
			CheckboxIndicator().Checked(),
			CheckboxIndicator().Checked().VariantSubtle(),
			RadioIndicator().Checked(),
			HtmlInput().Type(CheckboxInputType).Checked(),
		).Element().Style(CssFlex(), ItemsCenter(), Gap(3)),
	).Element().Style(CssGrid(), Gap(3), Px(4), Py(4), Border(), BorderColor(TokenBorder), RoundedMd())
}
