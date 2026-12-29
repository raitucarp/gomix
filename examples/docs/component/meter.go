package component

func init() {
	Register(ComponentPage{
		Name:        "Meter",
		Summary:     "A gauge that shows a measurement within a known range, such as disk use.",
		AlsoKnownAs: []string{"Gauge"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicMeter),
			Demonstrate("With a label and value", labelledMeter),
			Demonstrate("Low, high and optimum", meterRanges),
			Demonstrate("Sizes", meterSizes),
			Demonstrate("Custom range and value text", customMeter),
		},
		Parts: []AnatomyPart{
			Anatomy("Meter", "div", "Holds the label, the value text and the gauge."),
			Anatomy("MeterLabel", "span", "What the gauge measures; it names the gauge."),
			Anatomy("MeterValueText", "span", "The value, as a percentage unless given text."),
			Anatomy("Track", "meter", "The native meter element."),
		},
		Accessibility: []string{
			"The gauge is a native meter element, announced with its value; use Progress for a task that finishes.",
			"Low, High and Optimum tell the browser which part of the range is good: the gauge turns amber or red outside it.",
		},
	})
}

func basicMeter() IsComponent {
	return Meter().Value(35).AriaLabel("Battery")
}

func labelledMeter() IsComponent {
	return Meter(MeterLabel(Text("Storage used")), MeterValueText()).Value(72)
}

func meterRanges() IsComponent {
	return Div(
		Meter(MeterLabel(Text("Good")), MeterValueText()).Value(20).Low(60).High(85).Optimum(10),
		Meter(MeterLabel(Text("Getting full")), MeterValueText()).Value(70).Low(60).High(85).Optimum(10),
		Meter(MeterLabel(Text("Almost full")), MeterValueText()).Value(95).Low(60).High(85).Optimum(10),
	).Element().Style(CssGrid(), Gap(4))
}

func meterSizes() IsComponent {
	return Div(
		Meter().Value(40).SizeSmall().AriaLabel("Small"),
		Meter().Value(60).SizeMedium().AriaLabel("Medium"),
		Meter().Value(80).SizeLarge().AriaLabel("Large"),
	).Element().Style(CssGrid(), Gap(4))
}

func customMeter() IsComponent {
	return Meter(MeterLabel(Text("Memory")), MeterValueText(Text("6 of 16 GB"))).Max(16).Value(6).VariantSubtle().PaletteTeal()
}
