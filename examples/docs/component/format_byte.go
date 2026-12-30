package component

func init() {
	Register(ComponentPage{
		Name:        "FormatByte",
		Summary:     "A size in bytes or bits, scaled to a readable unit and written for a locale.",
		AlsoKnownAs: []string{"File size", "Byte format"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFormatByte),
			Demonstrate("Sizes", formatByteSizes),
			Demonstrate("Binary units", formatByteBinary),
			Demonstrate("Bits", formatByteBits),
			Demonstrate("Unit display", formatByteUnitDisplays),
			Demonstrate("Locales", formatByteLocales),
			Demonstrate("Fraction digits", formatByteFractionDigits),
			Demonstrate("In a file list", formatByteFileList),
			Demonstrate("Formatted again in the browser", formatByteRefresh),
		},
		Parts: []AnatomyPart{
			Anatomy("FormatByte", "data", "The formatted size as text; its value attribute keeps the exact count."),
		},
		Accessibility: []string{
			"The size is text rendered on the server, read like any other text.",
			"The long unit display spells units out, for places where symbols such as MB would be unclear.",
		},
	})
}

func basicFormatByte() IsComponent {
	return FormatByte(1450000)
}

func formatByteSizes() IsComponent {
	return FormatByteColumn(
		FormatByte(512),
		FormatByte(2048),
		FormatByte(1450000),
		FormatByte(999999),
		FormatByte(7300000000),
		FormatByte(3200000000000),
	)
}

func formatByteBinary() IsComponent {
	return FormatByteColumn(
		FormatByte(1024).UnitSystemBinary(),
		FormatByte(1450000).UnitSystemBinary(),
		FormatByte(8589934592).UnitSystemBinary(),
	)
}

func formatByteBits() IsComponent {
	return FormatByteColumn(
		FormatByte(1450000).UnitBit(),
		FormatByte(100000000).UnitBit().UnitDisplayLong(),
		FormatByte(1048576).UnitBit().UnitSystemBinary(),
	)
}

func formatByteUnitDisplays() IsComponent {
	return FormatByteColumn(
		FormatByte(1450000).UnitDisplayShort(),
		FormatByte(1450000).UnitDisplayNarrow(),
		FormatByte(1450000).UnitDisplayLong(),
		FormatByte(1450000).UnitSystemBinary().UnitDisplayLong(),
	)
}

func formatByteLocales() IsComponent {
	return FormatByteColumn(
		FormatByte(1450000).LocaleGerman(),
		FormatByte(1450000).LocaleFrench(),
		FormatByte(1450000).LocaleJapanese(),
		FormatByte(1450000).LocaleIndonesian(),
	)
}

func formatByteFractionDigits() IsComponent {
	return FormatByteColumn(
		FormatByte(1234567).MaximumFractionDigits(0),
		FormatByte(1234567).MaximumFractionDigits(1),
		FormatByte(1234567),
	)
}

func formatByteFileList() IsComponent {
	return SimpleGrid(
		StyledText(Text("report.pdf")).AsSpan(), FormatByte(2480000).Tabular(),
		StyledText(Text("photo.jpg")).AsSpan(), FormatByte(812000).Tabular(),
		StyledText(Text("backup.zip")).AsSpan(), FormatByte(15400000000).Tabular(),
	).Columns(2).Gap(1).Component().JustifyItemsStart()
}

func formatByteRefresh() IsComponent {
	return FormatByteColumn(
		FormatByte(1450000).LocaleGerman().Refresh(),
		FormatByte(1450000).UnitSystemBinary().ReaderLocale(),
	)
}

// FormatByteColumn stacks formatted sizes, one under another.
func FormatByteColumn(sizes ...IsComponent) *StackRootComponent {
	return Stack(sizes...).Gap(1)
}
