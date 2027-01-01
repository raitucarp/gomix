package contacts

// NewContactDialog holds the form that adds a contact. The form is an
// ordinary post to the page. When the server refuses it, the page comes
// back with the dialog already open (DefaultOpen), the fields as typed and
// a problem beside each bad one.
func NewContactDialog(draft Draft) IsComponent {
	dialog := Dialog(newContactPanel,
		DialogTrigger(LuUserPlus(), Text("Add a contact")),
		DialogBackdrop(),
		DialogContent(
			DialogHeader(
				DialogTitle(Text("Add a contact")),
				DialogDescription(Text("Their name and email address are needed; a telephone number is up to you.")),
			),
			DialogBody(
				Form(
					Stack(
						labelledField("Name", draft.NameProblem, true,
							Input().Name(nameField).Value(draft.Name).MaxLength(longestName).AutoComplete("name")),
						labelledField("Email", draft.EmailProblem, true,
							Input().TypeEmail().Name(emailField).Value(draft.Email).AutoComplete("email")),
						labelledField("Telephone", draft.PhoneProblem, false,
							Input().TypeTelephone().Name(phoneField).Value(draft.Phone).AutoComplete("tel")),
						Button(Text("Add them")).TypeSubmit().VariantSolid().PaletteTeal(),
					).Gap(4).AlignStart(),
				).Action(string(ContactsRoute.Path())).MethodPost(),
			),
			DialogCloseTrigger(),
		),
	)
	if !draft.Valid() {
		dialog = dialog.DefaultOpen()
	}
	return dialog
}

// labelledField is a labelled field around control, required or not, and
// marked invalid with problem when there is one.
func labelledField(label string, problem string, required bool, control IsComponent) IsComponent {
	labelled := Field(
		FieldLabel(Text(label)),
		control,
		If(problem != "", FieldErrorText(FieldErrorIcon(), Text(problem))),
	)
	if required {
		labelled = labelled.Required()
	}
	if problem != "" {
		labelled = labelled.Invalid()
	}
	return labelled
}
