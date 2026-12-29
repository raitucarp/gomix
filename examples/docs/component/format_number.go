package component

func init() {
	Register(ComponentPage{
		Name:        "FormatNumber",
		Summary:     "A number written for a locale: as a decimal, a percentage, an amount of money, a measurement or a compact figure.",
		AlsoKnownAs: []string{"Number format", "Intl.NumberFormat"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFormatNumber),
			Demonstrate("Locales", formatNumberLocales),
			Demonstrate("Percentages", formatNumberPercentages),
			Demonstrate("Currencies", formatNumberCurrencies),
			Demonstrate("Currency display", formatNumberCurrencyDisplays),
			Demonstrate("Units", formatNumberUnits),
			Demonstrate("Compact notation", formatNumberCompact),
			Demonstrate("Scientific and engineering notation", formatNumberScientific),
			Demonstrate("Signs", formatNumberSigns),
			Demonstrate("Fraction digits", formatNumberFractionDigits),
			Demonstrate("Tabular figures", formatNumberTabular),
			Demonstrate("Formatted again in the browser", formatNumberRefresh),
		},
		Parts: []AnatomyPart{
			Anatomy("FormatNumber", "data", "The formatted number as text; its value attribute keeps the number itself."),
		},
		Accessibility: []string{
			"The number is text in the page, rendered on the server, so it is read and indexed like any other text.",
			"The data element's value attribute carries the exact number for scripts and machines.",
			"Without JavaScript the server's text stays; Refresh and ReaderLocale only replace it once Alpine starts.",
		},
	})
}

func basicFormatNumber() IsComponent {
	return FormatNumber(1234567.891)
}

func formatNumberLocales() IsComponent {
	return formatNumberList(
		FormatNumber(1234567.891).LocaleEnglish(),
		FormatNumber(1234567.891).LocaleGerman(),
		FormatNumber(1234567.891).LocaleFrench(),
		FormatNumber(1234567.891).LocaleSpanish(),
		FormatNumber(1234567.891).LocaleBrazilianPortuguese(),
		FormatNumber(1234567.891).LocaleJapanese(),
		FormatNumber(1234567.891).LocaleIndonesian(),
	)
}

func formatNumberPercentages() IsComponent {
	return formatNumberList(
		FormatNumber(0.145).Percent(),
		FormatNumber(0.145).Percent().MaximumFractionDigits(1),
		FormatNumber(0.145).Percent().LocaleGerman(),
		FormatNumber(0.145).Percent().LocaleFrench(),
	)
}

func formatNumberCurrencies() IsComponent {
	return formatNumberList(
		FormatNumber(1299.5).CurrencyUnitedStatesDollar(),
		FormatNumber(1299.5).CurrencyEuro().LocaleGerman(),
		FormatNumber(1299.5).CurrencyPoundSterling().LocaleBritishEnglish(),
		FormatNumber(1299.5).CurrencyJapaneseYen().LocaleJapanese(),
		FormatNumber(1299.5).CurrencyIndonesianRupiah().LocaleIndonesian(),
		FormatNumber(1299.5).CurrencyBrazilianReal().LocaleBrazilianPortuguese(),
	)
}

func formatNumberCurrencyDisplays() IsComponent {
	return formatNumberList(
		FormatNumber(42).CurrencyCanadianDollar().CurrencyDisplaySymbol(),
		FormatNumber(42).CurrencyCanadianDollar().CurrencyDisplayNarrowSymbol(),
		FormatNumber(42).CurrencyCanadianDollar().CurrencyDisplayCode(),
	)
}

func formatNumberUnits() IsComponent {
	return formatNumberList(
		FormatNumber(16).UnitKilometer(),
		FormatNumber(16).UnitKilometer().UnitDisplayNarrow(),
		FormatNumber(16).UnitKilometer().UnitDisplayLong(),
		FormatNumber(21.5).UnitCelsius(),
		FormatNumber(88).UnitKilometerPerHour(),
		FormatNumber(2.5).UnitLiter().UnitDisplayLong(),
		FormatNumber(1).UnitMile().UnitDisplayLong(),
	)
}

func formatNumberCompact() IsComponent {
	return formatNumberList(
		FormatNumber(1250).NotationCompact(),
		FormatNumber(1250000).NotationCompact(),
		FormatNumber(1250000).NotationCompact().CompactDisplayLong(),
		FormatNumber(3400000000).NotationCompact(),
		FormatNumber(1250000).NotationCompact().LocaleGerman(),
		FormatNumber(1250000).NotationCompact().LocaleJapanese(),
	)
}

func formatNumberScientific() IsComponent {
	return formatNumberList(
		FormatNumber(123456).NotationScientific(),
		FormatNumber(123456).NotationEngineering(),
		FormatNumber(0.000123).NotationScientific(),
	)
}

func formatNumberSigns() IsComponent {
	return formatNumberList(
		FormatNumber(5).SignDisplayAlways(),
		FormatNumber(-5).SignDisplayNever(),
		FormatNumber(0).SignDisplayExceptZero(),
		FormatNumber(-0.25).Percent().SignDisplayNegative(),
	)
}

func formatNumberFractionDigits() IsComponent {
	return formatNumberList(
		FormatNumber(3.14159).MaximumFractionDigits(2),
		FormatNumber(3).MinimumFractionDigits(2),
		FormatNumber(1234567).NoGrouping(),
	)
}

func formatNumberTabular() IsComponent {
	return Div(
		FormatNumber(111.11).Tabular(),
		FormatNumber(999.99).Tabular(),
	).Element().Style(CssGrid(), JustifyItemsEnd(), Gap(1))
}

func formatNumberRefresh() IsComponent {
	return formatNumberList(
		FormatNumber(1234.5).CurrencyEuro().LocaleGerman().Refresh(),
		FormatNumber(1234.5).CurrencyEuro().ReaderLocale(),
	)
}

// formatNumberList stacks formatted numbers.
func formatNumberList(numbers ...IsElement) *HtmlElement {
	return Div(numbers...).Element().Style(CssGrid(), Gap(1))
}
