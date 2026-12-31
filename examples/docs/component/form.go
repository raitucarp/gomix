package component

func init() {
	Register(ComponentPage{
		Name:        "Form",
		Summary:     "A form that stacks its fields and sets where and how they are sent.",
		AlsoKnownAs: []string{"Form element"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicForm),
			Demonstrate("Sending with post", formWithPost),
			Demonstrate("Spacing", formSpacing),
			Demonstrate("Checked by the server", formWithoutValidation),
		},
		Parts: []AnatomyPart{
			Anatomy("Form", "form", "Holds the fields and the button that sends them."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter", "In a text field, sends the form through its first submit button."),
		},
		Accessibility: []string{
			"Give every control a label, with Field and FieldLabel, so it is announced and its text is a target too.",
			"A form with a name, or one labelled by a heading, becomes a form landmark that screen readers list.",
			"Keep the browser's checks unless the server answers with errors next to each field: NoValidate turns them off.",
		},
	})
}

func basicForm() IsComponent {
	return Form(
		Field(FieldLabel(Text("Search the docs")), Input().TypeSearch().Name("query")),
		Button(Text("Search")).TypeSubmit().Component().JustifySelfStart(),
	).Action("/search")
}

func formWithPost() IsComponent {
	return Form(
		Field(FieldLabel(Text("Email")), Input().TypeEmail().Name("email").AutoComplete("email")).Required(),
		Field(FieldLabel(Text("Frequency")), NativeSelect(
			NativeSelectOption("weekly", Text("Weekly")),
			NativeSelectOption("monthly", Text("Monthly")),
		).Name("frequency")),
		Button(Text("Subscribe")).TypeSubmit().VariantSolid().Component().JustifySelfStart(),
	).Action("/subscribe").MethodPost().Component().MaxWMd()
}

func formSpacing() IsComponent {
	return SimpleGrid(
		Form(
			Field(FieldLabel(Text("Name")), Input().Name("compact-name")),
			Field(FieldLabel(Text("City")), Input().Name("compact-city")),
		).Gap(2),
		Form(
			Field(FieldLabel(Text("Name")), Input().Name("roomy-name")),
			Field(FieldLabel(Text("City")), Input().Name("roomy-city")),
		).Gap(10),
	).Columns(2).Gap(8)
}

func formWithoutValidation() IsComponent {
	return Form(
		Field(
			FieldLabel(Text("Coupon code")),
			Input().Name("coupon"),
			FieldHelperText(Text("The server checks the code and answers with an error if it has expired.")),
		).Required(),
		Button(Text("Apply")).TypeSubmit().Component().JustifySelfStart(),
	).Action("/coupon").MethodPost().NoValidate().Component().MaxWMd()
}
