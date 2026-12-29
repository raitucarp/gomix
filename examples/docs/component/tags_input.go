package component

func init() {
	Register(ComponentPage{
		Name:        "TagsInput",
		Summary:     "A field that turns what is typed into a list of tags.",
		AlsoKnownAs: []string{"Chips input", "Token field", "Multi-value input"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicTagsInput),
			Demonstrate("At most five", limitedTagsInput),
			Demonstrate("Validated tags", validatedTagsInput),
			Demonstrate("Another delimiter", semicolonTagsInput),
			Demonstrate("Variants", tagsInputVariants),
			Demonstrate("Sizes", tagsInputSizes),
			Demonstrate("States", tagsInputStates),
		},
		Parts: []AnatomyPart{
			Anatomy("TagsInput", "div", "Holds the tags, the text box and the template for new tags."),
			Anatomy("Control", "div", "The box around the tags and the text box."),
			Anatomy("Item", "span", "One tag: its text, the hidden input that submits it, and its remove button."),
			Anatomy("Input", "input", "The text box new tags are typed into."),
			Anatomy("Item delete trigger", "button", "Removes its tag."),
			Anatomy("Live region", "span", "Announces added, removed and rejected tags."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, comma", "Adds the typed text as a tag."),
			Keystroke("Ctrl + V", "Adds every tag in the pasted text."),
			Keystroke("Backspace", "In the empty text box, selects the last tag; pressed again, removes it."),
			Keystroke("Arrow Left, Arrow Right", "Moves the selection between tags and back to the text box."),
			Keystroke("Delete", "Removes the selected tag."),
			Keystroke("Escape", "Clears the selection."),
		},
		Accessibility: []string{
			"Each tag submits as its own value under the field's name, like the options of a multiple select.",
			"Without JavaScript the text box submits what was typed under the same name: split each value on the delimiter to read the tags either way.",
			"Remove buttons are labelled with their tag, such as \"Remove go\", and left out of the Tab order: Backspace and Delete remove tags from the keyboard.",
			"Rejected text stays in the text box, marks the field invalid and is announced with the reason.",
		},
	})
}

func basicTagsInput() IsComponent {
	return TagsInput().
		Name("topics").
		Label("Topics").
		DefaultValue("go", "web", "components").
		Placeholder("Add a topic")
}

func limitedTagsInput() IsComponent {
	return TagsInput().Name("skills").Label("Skills").DefaultValue("Design", "Writing").Maximum(5).Placeholder("Up to five skills")
}

func validatedTagsInput() IsComponent {
	return TagsInput().
		Name("invitees").
		Label("Invitees").
		Pattern(`[^@\s]+@[^@\s]+\.[^@\s]+`).
		Placeholder("Type an email address and press Enter")
}

func semicolonTagsInput() IsComponent {
	return TagsInput().Name("cities").Label("Cities").Delimiter(";").DefaultValue("Paris", "Washington, D.C.").Placeholder("Separate cities with ;")
}

func tagsInputVariants() IsComponent {
	return Div(
		TagsInput().DefaultValue("outline").VariantOutline(),
		TagsInput().DefaultValue("subtle").VariantSubtle(),
		TagsInput().DefaultValue("flushed").VariantFlushed(),
	).Element().Style(CssGrid(), Gap(4), MaxWMd())
}

func tagsInputSizes() IsComponent {
	return Div(
		TagsInput().DefaultValue("extra", "small").SizeExtraSmall(),
		TagsInput().DefaultValue("small").SizeSmall(),
		TagsInput().DefaultValue("medium").SizeMedium(),
		TagsInput().DefaultValue("large").SizeLarge(),
	).Element().Style(CssGrid(), Gap(4), MaxWMd())
}

func tagsInputStates() IsComponent {
	return Div(
		TagsInput().DefaultValue("not-an-email").Invalid(),
		TagsInput().DefaultValue("disabled").Disabled(),
		TagsInput().DefaultValue("read", "only").ReadOnly(),
		TagsInput().DefaultValue("teal").PaletteTeal(),
	).Element().Style(CssGrid(), Gap(4), MaxWMd())
}
