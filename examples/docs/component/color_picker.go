package component

func init() {
	Register(ComponentPage{
		Name:        "ColorPicker",
		Summary:     "A colour picker with a saturation area, hue and alpha sliders, channel inputs, an eyedropper and swatches, in a popover or inline.",
		AlsoKnownAs: []string{"Colour input", "Colour chooser"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicColorPicker),
			Demonstrate("Inline", inlineColorPicker),
			Demonstrate("With swatches", swatchColorPicker),
			Demonstrate("Formats", colorPickerFormats),
			Demonstrate("Without alpha", opaqueColorPicker),
			Demonstrate("Sizes", colorPickerSizes),
			Demonstrate("Disabled", disabledColorPicker),
		},
		Parts: []AnatomyPart{
			Anatomy("ColorPicker", "div", "Holds the native colour input and the picker."),
			Anatomy("Label", "label", "Names the picker."),
			Anatomy("Native input", "input", "A native colour input: the picker without JavaScript."),
			Anatomy("Trigger", "button", "Opens the popover; shows a swatch and the value."),
			Anatomy("Content", "div", "The picker, in a popover or inline."),
			Anatomy("Area", "div", "Sets saturation across and brightness up, with its thumb."),
			Anatomy("Channel slider", "div", "Sets the hue or the alpha."),
			Anatomy("Eyedropper trigger", "button", "Picks a colour from the screen, where the browser can."),
			Anatomy("Format select", "select", "Chooses hex, rgb or hsl."),
			Anatomy("Channel input", "input", "Edits one channel of the colour in the chosen format."),
			Anatomy("Swatch trigger", "button", "Picks a preset colour."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the trigger, opens the popover."),
			Keystroke("Escape", "Closes the popover."),
			Keystroke("Arrow keys", "On the area thumb, change saturation and brightness; on a slider thumb, change the hue or alpha."),
			Keystroke("Shift + arrow keys", "Take ten times larger steps."),
			Keystroke("Page Up, Page Down", "Change brightness on the area, or the hue or alpha by a tenth."),
			Keystroke("Home, End", "Go to the lowest or highest value."),
		},
		Accessibility: []string{
			"Without JavaScript the native colour input is the picker and submits a hex colour; with it, a hidden input submits the colour in the chosen format, with alpha when translucent.",
			"The popover uses the popover attribute, so the browser closes it on Escape or a click outside and returns focus to the trigger.",
			"The area thumb and the slider thumbs are sliders with value text such as \"Saturation 40%, brightness 80%\".",
			"The eyedropper button shows only where the browser supports it.",
		},
	})
}

func basicColorPicker() IsComponent {
	return ColorPicker().Name("brand").Label("Brand colour").DefaultValue("#eb5e41")
}

func inlineColorPicker() IsComponent {
	return ColorPicker().Name("accent").Label("Accent").DefaultValue("#3b82f6").Inline()
}

func swatchColorPicker() IsComponent {
	return ColorPicker().
		Name("label").
		Label("Label colour").
		DefaultValue("#22c55e").
		Inline().
		Swatches("#ef4444", "#f97316", "#eab308", "#22c55e", "#06b6d4", "#3b82f6", "#8b5cf6", "#ec489980")
}

func colorPickerFormats() IsComponent {
	return Div(
		ColorPicker().Label("Hex").DefaultValue("#0ea5e9cc"),
		ColorPicker().Label("RGB").DefaultValue("rgb(14 165 233 / 0.8)").FormatRgb(),
		ColorPicker().Label("HSL").DefaultValue("hsl(199 89% 48%)").FormatHsl(),
	).Element().Style(CssFlex(), FlexWrap(), Gap(6))
}

func opaqueColorPicker() IsComponent {
	return ColorPicker().Name("background").Label("Background").DefaultValue("#f1f5f9").WithoutAlpha().Inline()
}

func colorPickerSizes() IsComponent {
	return Div(
		ColorPicker().Label("Small").DefaultValue("#a855f7").Inline().SizeSmall(),
		ColorPicker().Label("Large").DefaultValue("#a855f7").Inline().SizeLarge(),
	).Element().Style(CssFlex(), FlexWrap(), ItemsStart(), Gap(6))
}

func disabledColorPicker() IsComponent {
	return ColorPicker().Label("Locked colour").DefaultValue("#64748b").Disabled()
}
