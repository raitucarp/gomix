package component

func init() {
	Register(ComponentPage{
		Name:        "Editable",
		Summary:     "Text that turns into a field when edited, for renaming in place.",
		AlsoKnownAs: []string{"Inline edit", "Click to edit", "In-place editor"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicEditable),
			Demonstrate("With buttons", editableWithControls),
			Demonstrate("Double click to edit", doubleClickEditable),
			Demonstrate("Several lines", multilineEditable),
			Demonstrate("Placeholder", placeholderEditable),
			Demonstrate("Sizes", editableSizes),
			Demonstrate("States", editableStates),
		},
		Parts: []AnatomyPart{
			Anatomy("Editable", "div", "Holds the preview, the field and the buttons."),
			Anatomy("EditablePreview", "span", "Shows the saved text, or the placeholder, while not editing."),
			Anatomy("EditableInput", "input", "The one-line field; it carries the name and submits the text."),
			Anatomy("EditableTextarea", "textarea", "The field for text of several lines, in place of EditableInput."),
			Anatomy("EditableControl", "div", "Groups the buttons."),
			Anatomy("EditableEditTrigger", "button", "Starts editing; shown while not editing."),
			Anatomy("EditableSubmitTrigger", "button", "Saves the edit; shown while editing."),
			Anatomy("EditableCancelTrigger", "button", "Discards the edit; shown while editing."),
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

func basicEditable() IsComponent {
	return Editable(EditablePreview(), EditableInput()).
		Name("title").
		Label("Report title").
		DefaultValue("Quarterly report")
}

func editableWithControls() IsComponent {
	return Editable(
		EditablePreview(),
		EditableInput(),
		EditableControl(EditableEditTrigger(), EditableSubmitTrigger(), EditableCancelTrigger()),
	).Name("name").Label("Project name").DefaultValue("Gomix docs").ActivationNone()
}

func doubleClickEditable() IsComponent {
	return Editable(EditablePreview(), EditableInput()).
		Label("File name").
		DefaultValue("holiday-photos.zip").
		ActivationDoubleClick()
}

func multilineEditable() IsComponent {
	return Editable(
		EditablePreview(),
		EditableTextarea(),
		EditableControl(EditableSubmitTrigger(Text("Save")), EditableCancelTrigger(Text("Cancel"))),
	).Name("bio").Label("Biography").DefaultValue("Writes Go by day and bakes bread by night.").ActivationClick()
}

func placeholderEditable() IsComponent {
	return Editable(EditablePreview(), EditableInput()).
		Name("nickname").
		Label("Nickname").
		Placeholder("Add a nickname")
}

func editableSizes() IsComponent {
	return Div(
		Editable(EditablePreview(), EditableInput(), EditableControl(EditableEditTrigger())).DefaultValue("Small").SizeSmall(),
		Editable(EditablePreview(), EditableInput(), EditableControl(EditableEditTrigger())).DefaultValue("Medium").SizeMedium(),
		Editable(EditablePreview(), EditableInput(), EditableControl(EditableEditTrigger())).DefaultValue("Large").SizeLarge(),
	).Element().Style(CssGrid(), Gap(3), MaxWSm())
}

func editableStates() IsComponent {
	return Div(
		Editable(EditablePreview(), EditableInput()).DefaultValue("Too long a name for this field").Invalid(),
		Editable(EditablePreview(), EditableInput()).DefaultValue("Disabled").Disabled(),
		Editable(EditablePreview(), EditableInput()).DefaultValue("Read only").ReadOnly(),
	).Element().Style(CssGrid(), Gap(3), MaxWSm())
}
