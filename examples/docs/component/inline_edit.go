package component

func init() {
	Register(ComponentPage{
		Name:        "InlineEdit",
		Summary:     "Text that turns into a field when edited, for renaming in place.",
		AlsoKnownAs: []string{"Editable", "Click to edit", "In-place editor"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicInlineEdit),
			Demonstrate("With buttons", inlineEditWithControls),
			Demonstrate("Double click to edit", doubleClickInlineEdit),
			Demonstrate("Several lines", multilineInlineEdit),
			Demonstrate("Placeholder", placeholderInlineEdit),
			Demonstrate("Sizes", inlineEditSizes),
			Demonstrate("States", inlineEditStates),
		},
		Parts: []AnatomyPart{
			Anatomy("InlineEdit", "div", "Holds the preview, the field and the buttons."),
			Anatomy("InlineEditPreview", "span", "Shows the saved text, or the placeholder, while not editing."),
			Anatomy("InlineEditInput", "input", "The one-line field; it carries the name and submits the text."),
			Anatomy("InlineEditTextarea", "textarea", "The field for text of several lines, in place of InlineEditInput."),
			Anatomy("InlineEditControl", "div", "Groups the buttons."),
			Anatomy("InlineEditEditTrigger", "button", "Starts editing; shown while not editing."),
			Anatomy("InlineEditSubmitTrigger", "button", "Saves the edit; shown while editing."),
			Anatomy("InlineEditCancelTrigger", "button", "Discards the edit; shown while editing."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "On the preview, starts editing."),
			Keystroke("Enter", "Saves the edit (Ctrl + Enter or Cmd + Enter in a textarea)."),
			Keystroke("Escape", "Discards the edit and shows the saved text."),
			Keystroke("Tab", "Leaving the field saves the edit, unless Submit says otherwise."),
		},
		Accessibility: []string{
			"Without JavaScript the field stays visible and submits like any input; the preview and the buttons need the script and stay hidden.",
			"The preview takes focus, so keyboard users can start editing, and focus returns to it after saving.",
			"Buttons that only show an icon are labelled \"Edit\", \"Save\" and \"Cancel\".",
		},
	})
}

func basicInlineEdit() IsComponent {
	return InlineEdit(InlineEditPreview(), InlineEditInput()).
		Name("title").
		Label("Report title").
		DefaultValue("Quarterly report")
}

func inlineEditWithControls() IsComponent {
	return InlineEdit(
		InlineEditPreview(),
		InlineEditInput(),
		InlineEditControl(InlineEditEditTrigger(), InlineEditSubmitTrigger(), InlineEditCancelTrigger()),
	).Name("name").Label("Project name").DefaultValue("Gomix docs").ActivationNone()
}

func doubleClickInlineEdit() IsComponent {
	return InlineEdit(InlineEditPreview(), InlineEditInput()).
		Label("File name").
		DefaultValue("holiday-photos.zip").
		ActivationDoubleClick()
}

func multilineInlineEdit() IsComponent {
	return InlineEdit(
		InlineEditPreview(),
		InlineEditTextarea(),
		InlineEditControl(InlineEditSubmitTrigger(Text("Save")), InlineEditCancelTrigger(Text("Cancel"))),
	).Name("bio").Label("Biography").DefaultValue("Writes Go by day and bakes bread by night.").ActivationClick()
}

func placeholderInlineEdit() IsComponent {
	return InlineEdit(InlineEditPreview(), InlineEditInput()).
		Name("nickname").
		Label("Nickname").
		Placeholder("Add a nickname")
}

func inlineEditSizes() IsComponent {
	return Div(
		InlineEdit(InlineEditPreview(), InlineEditInput(), InlineEditControl(InlineEditEditTrigger())).DefaultValue("Small").SizeSmall(),
		InlineEdit(InlineEditPreview(), InlineEditInput(), InlineEditControl(InlineEditEditTrigger())).DefaultValue("Medium").SizeMedium(),
		InlineEdit(InlineEditPreview(), InlineEditInput(), InlineEditControl(InlineEditEditTrigger())).DefaultValue("Large").SizeLarge(),
	).Element().Style(CssGrid(), Gap(3), MaxWSm())
}

func inlineEditStates() IsComponent {
	return Div(
		InlineEdit(InlineEditPreview(), InlineEditInput()).DefaultValue("Too long a name for this field").Invalid(),
		InlineEdit(InlineEditPreview(), InlineEditInput()).DefaultValue("Disabled").Disabled(),
		InlineEdit(InlineEditPreview(), InlineEditInput()).DefaultValue("Read only").ReadOnly(),
	).Element().Style(CssGrid(), Gap(3), MaxWSm())
}
