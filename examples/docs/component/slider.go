package component

func init() {
	Register(ComponentPage{
		Name:        "Slider",
		Summary:     "A control for choosing a number, or a range between two numbers, by dragging along a track.",
		AlsoKnownAs: []string{"Range input", "Range slider", "Track bar"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicSlider),
			Demonstrate("Range", rangeSlider),
			Demonstrate("Marks", markedSlider),
			Demonstrate("Steps", steppedSlider),
			Demonstrate("Vertical", verticalSliders),
			Demonstrate("Variants", sliderVariants),
			Demonstrate("Sizes", sliderSizes),
			Demonstrate("Disabled", disabledSlider),
		},
		Parts: []AnatomyPart{
			Anatomy("Slider", "div", "Holds the label, the value text and the control."),
			Anatomy("Label", "label", "Names the slider; points at its first input."),
			Anatomy("Value text", "output", "Shows the value, or both ends of a range."),
			Anatomy("Control", "div", "The area the inputs, the track and the marks share."),
			Anatomy("Input", "input", "A native range input per value: it submits the value and is the slider without JavaScript."),
			Anatomy("Track", "div", "The drawn track, holding the filled range and the thumbs."),
			Anatomy("Thumb", "div", "Marks a value; on a range slider it takes focus and the keyboard."),
			Anatomy("Marker group", "div", "Labelled points along the track."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Arrow Right, Arrow Up", "Increases the value by one step."),
			Keystroke("Arrow Left, Arrow Down", "Decreases the value by one step."),
			Keystroke("Page Up, Page Down", "Changes the value by the large step."),
			Keystroke("Home, End", "Goes to the minimum or the maximum."),
		},
		Accessibility: []string{
			"A single-value slider is a native range input lying transparent over the drawn track, so pointer, keyboard and assistive technology use the native control.",
			"A range slider's thumbs are sliders labelled \"Minimum\" and \"Maximum\" (or the label followed by those words), each limited by the other.",
			"Both ends of a range submit under the slider's name, the lower first; without JavaScript the two native inputs show instead.",
			"Marks are decoration, hidden from assistive technology: the inputs carry the values.",
		},
	})
}

func basicSlider() IsComponent {
	return Slider().Name("volume").Label("Volume").DefaultValue(40).ShowValue()
}

func rangeSlider() IsComponent {
	return Slider().
		Name("price").
		Label("Price").
		Minimum(0).
		Maximum(500).
		Step(10).
		DefaultValue(100, 350).
		MinimumStepsBetween(5).
		ShowValue()
}

func markedSlider() IsComponent {
	return Slider().
		Name("quality").
		Label("Quality").
		DefaultValue(50).
		Mark(0, "Low").
		Mark(50, "Medium").
		Mark(100, "High")
}

func steppedSlider() IsComponent {
	return Slider().Name("rating").Label("Rating").Minimum(1).Maximum(5).Step(1).DefaultValue(3).Marks(1, 2, 3, 4, 5).ShowValue()
}

func verticalSliders() IsComponent {
	return Div(
		Slider().Label("Bass").DefaultValue(30).OrientationVertical(),
		Slider().Label("Middle").DefaultValue(55).OrientationVertical(),
		Slider().Label("Treble").DefaultValue(70).OrientationVertical().Marks(0, 50, 100),
		Slider().Label("Band").DefaultValue(25, 75).OrientationVertical(),
	).Element().Style(CssFlex(), Gap(10))
}

func sliderVariants() IsComponent {
	return Div(
		Slider().Label("Outline").DefaultValue(40).VariantOutline(),
		Slider().Label("Solid").DefaultValue(60).VariantSolid(),
		Slider().Label("Solid range").DefaultValue(20, 80).VariantSolid().PaletteGreen(),
	).Element().Style(CssGrid(), Gap(6), MaxWMd())
}

func sliderSizes() IsComponent {
	return Div(
		Slider().Label("Small").DefaultValue(30).SizeSmall(),
		Slider().Label("Medium").DefaultValue(50).SizeMedium(),
		Slider().Label("Large").DefaultValue(70).SizeLarge(),
	).Element().Style(CssGrid(), Gap(6), MaxWMd())
}

func disabledSlider() IsComponent {
	return Slider().Label("Brightness").DefaultValue(60).Disabled()
}
