package component

func init() {
	Register(ComponentPage{
		Name:        "Field",
		Summary:     "Gives any form control a label, helper text, an error message and a required mark, wired together for assistive technology.",
		AlsoKnownAs: []string{"Form field", "Form control", "Form group"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicField),
			Demonstrate("Required", requiredField),
			Demonstrate("Error message", invalidField),
			Demonstrate("Disabled and read-only", disabledAndReadOnlyFields),
			Demonstrate("Horizontal", horizontalFields),
			Demonstrate("Any control", fieldsAroundOtherControls),
			Demonstrate("Complete form", signUpForm),
		},
		Parts: []AnatomyPart{
			Anatomy("Field", "div", "Holds the parts and finds the control among its children."),
			Anatomy("FieldLabel", "label", "Names the control; ends with a required mark that shows when the field is required."),
			Anatomy("FieldHelperText", "div", "Explains what to enter; describes the control."),
			Anatomy("FieldErrorText", "div", "Says what is wrong; shown, and describes the control, only while the field is invalid."),
			Anatomy("FieldErrorIcon", "svg", "An optional alert icon at the start of the error text."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the control; clicking the label also focuses it."),
		},
		Accessibility: []string{
			"The field gives the control an id, unless it has one, and points the label at it: with for on native controls, with aria-labelledby on widgets such as a slider.",
			"Helper and error texts get ids and are listed in the control's aria-describedby, the error text only while the field is invalid.",
			"Invalid sets aria-invalid; required, disabled and read-only set the native attributes where the control has them and the ARIA ones otherwise.",
			"The control can come from any component: the field finds the first labelable element or form widget role among its children.",
		},
	})
}

func basicField() IsComponent {
	return Field(
		FieldLabel(Text("Email")),
		Input().TypeEmail().Name("email").Placeholder("you@example.com"),
		FieldHelperText(Text("We send the receipt here, and nothing else.")),
	)
}

func requiredField() IsComponent {
	return Field(
		FieldLabel(Text("Full name")),
		Input().Name("name").AutoComplete("name"),
	).Required()
}

func invalidField() IsComponent {
	return Field(
		FieldLabel(Text("Username")),
		Input().Name("username").Value("ada lovelace"),
		FieldHelperText(Text("Letters, digits and dashes.")),
		FieldErrorText(FieldErrorIcon(), Text("Spaces are not allowed.")),
	).Invalid()
}

func disabledAndReadOnlyFields() IsComponent {
	return Div(
		Field(
			FieldLabel(Text("Plan")),
			Input().Name("plan").Value("Free"),
			FieldHelperText(Text("Upgrades open next month.")),
		).Disabled(),
		Field(
			FieldLabel(Text("Account number")),
			Input().Name("account").Value("GMX-20431"),
			FieldHelperText(Text("Read-only: it is still submitted with the form.")),
		).ReadOnly(),
	).Element().Style(CssGrid(), Gap(6))
}

func horizontalFields() IsComponent {
	return Div(
		Field(
			FieldLabel(Text("First name")),
			Input().Name("first-name"),
		).OrientationHorizontal(),
		Field(
			FieldLabel(Text("Last name")),
			Input().Name("last-name"),
			FieldHelperText(Text("As it appears on your passport.")),
		).OrientationHorizontal(),
	).Element().Style(CssGrid(), Gap(4))
}

func fieldsAroundOtherControls() IsComponent {
	return Div(
		Field(
			FieldLabel(Text("Message")),
			Textarea().Name("message").Autoresize(),
			FieldHelperText(Text("The box grows as you type.")),
		),
		Field(
			FieldLabel(Text("Country")),
			NativeSelect(
				NativeSelectOption("id", Text("Indonesia")),
				NativeSelectOption("nl", Text("Netherlands")),
			).Name("country").Placeholder("Choose a country"),
			FieldErrorText(Text("Choose where you live.")),
		).Required().Invalid(),
		Field(
			FieldLabel(Text("Weekly digest")),
			Switch().Name("digest"),
			FieldHelperText(Text("One email every Monday.")),
		),
	).Element().Style(CssGrid(), Gap(6))
}

func signUpForm() IsComponent {
	submit := Button(Text("Create account")).Type(ButtonTypeSubmit).Element().Style(
		H(10), Px(4), RoundedMd(), FontMedium(), TextColor(TokenPaletteContrast), BgColor(TokenPaletteSolid),
		CursorPointer(), JustifySelfStart(),
	)
	return Form().Action("#sign-up").Method(GetFormMethod).Element().Children(
		Fieldset(
			FieldsetLegend(Text("Your account")),
			FieldsetHelperText(Text("Everything here can be changed later.")),
			FieldsetContent(
				Field(FieldLabel(Text("Full name")), Input().Name("name").AutoComplete("name")).Required(),
				Field(
					FieldLabel(Text("Email")),
					Input().TypeEmail().Name("email").AutoComplete("email"),
					FieldHelperText(Text("We send a link to confirm it.")),
				).Required(),
				Field(
					FieldLabel(Text("Password")),
					Input().TypePassword().Name("password").AutoComplete("new-password"),
					FieldHelperText(Text("At least 12 characters.")),
				).Required(),
				Field(
					FieldLabel(Text("Country")),
					NativeSelect(
						NativeSelectOption("id", Text("Indonesia")),
						NativeSelectOption("jp", Text("Japan")),
						NativeSelectOption("nl", Text("Netherlands")),
					).Name("country").Placeholder("Choose a country"),
				).Required(),
			),
		),
		Fieldset(
			FieldsetLegend(Text("Plan")),
			FieldsetContent(
				RadioCardGroup(
					RadioCard(RadioCardLabel(Text("Hobby")), RadioCardDescription(Text("Free, one project"))).Value("hobby"),
					RadioCard(RadioCardLabel(Text("Team")), RadioCardDescription(Text("$12 a month per seat"))).Value("team"),
				).Name("sign-up-plan").DefaultValue("hobby"),
				CheckboxGroup(
					Checkbox(Text("Daily backups")).Value("backups"),
					Checkbox(Text("Priority support")).Value("support"),
				).Name("extras"),
			),
		),
		Field(
			FieldLabel(Text("Anything else?")),
			Textarea().Name("notes").Rows(3),
		),
		Field(FieldLabel(Text("Send me product news")), Switch().Name("news").Checked()),
		Checkbox(Text("I accept the terms of service")).Name("terms").Required(),
		submit,
	).Style(CssGrid(), Gap(6), MaxWLg())
}
