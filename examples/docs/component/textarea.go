package component

func init() {
	Register(ComponentPage{
		Name:        "Textarea",
		Summary:     "A text box for several lines of text, which can grow with what is typed.",
		AlsoKnownAs: []string{"Multi-line text field", "Text area"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTextarea),
			Demonstrate("Variants", textareaVariants),
			Demonstrate("Sizes", textareaSizes),
			Demonstrate("Grows as you type", autoresizeTextarea),
			Demonstrate("Resize handle", textareaResizeModes),
			Demonstrate("States", textareaStates),
		},
		Parts: []AnatomyPart{
			Anatomy("Textarea", "textarea", "The native multi-line text box."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the textarea."),
			Keystroke("Enter", "Starts a new line."),
		},
		Accessibility: []string{
			"It is a native textarea: editing, spell checking and form submission are the browser's.",
			"Give it a name with a Field label.",
			"Autoresize uses CSS field-sizing where the browser supports it, and a small script elsewhere; without either, the textarea keeps its rows and scrolls.",
		},
	})
}

func basicTextarea() IsComponent {
	return Textarea().Name("feedback").Placeholder("Tell us what you think").Rows(4)
}

func textareaVariants() IsComponent {
	return Div(
		Textarea().VariantOutline().Placeholder("Outline"),
		Textarea().VariantSubtle().Placeholder("Subtle"),
		Textarea().VariantFlushed().Placeholder("Flushed"),
	).Element().Style(CssGrid(), Gap(4))
}

func textareaSizes() IsComponent {
	return Div(
		Textarea().SizeExtraSmall().Placeholder("Extra small"),
		Textarea().SizeSmall().Placeholder("Small"),
		Textarea().SizeMedium().Placeholder("Medium"),
		Textarea().SizeLarge().Placeholder("Large"),
		Textarea().SizeExtraLarge().Placeholder("Extra large"),
	).Element().Style(CssGrid(), Gap(4))
}

func autoresizeTextarea() IsComponent {
	return Field(
		FieldLabel(Text("Release notes")),
		Textarea().Name("notes").Autoresize().Placeholder("Start typing; the box grows with each line."),
		FieldHelperText(Text("No scroll bar, no resize handle.")),
	)
}

func textareaResizeModes() IsComponent {
	return Div(
		Textarea().ResizeNone().Placeholder("Fixed size"),
		Textarea().ResizeVertical().Placeholder("Taller or shorter (the default)"),
		Textarea().ResizeHorizontal().Placeholder("Wider or narrower"),
		Textarea().ResizeBoth().Placeholder("Any direction"),
	).Element().Style(CssGrid(), Gap(4))
}

func textareaStates() IsComponent {
	return Div(
		Textarea().Placeholder("Required").Required(),
		Textarea().Value("This text is too short.").Invalid(),
		Textarea().Value("Read-only text is still submitted.").ReadOnly(),
		Textarea().Placeholder("Disabled").Disabled(),
		Textarea().MaxLength(140).Placeholder("At most 140 characters"),
	).Element().Style(CssGrid(), Gap(4))
}
