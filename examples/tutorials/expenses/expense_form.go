package expenses

// ExpenseForm records an expense. It posts to the page itself, filled with
// draft and showing its problems. The amount is text, so 12,50 works as
// well as 12.50; the day is a date field; the category is a native select.
func ExpenseForm(draft Draft) IsComponent {
	options := make([]IsComponent, len(categories))
	for index, category := range categories {
		options[index] = NativeSelectOption(string(category), Text(string(category)))
	}
	category := NativeSelect(options...).Name(categoryField).Placeholder("Choose one")
	if draft.Category != "" {
		category = category.DefaultValue(draft.Category)
	}
	return Form(
		Stack(
			labelledField("What was it?", draft.DescriptionProblem,
				Input().Name(descriptionField).Value(draft.Description).MaxLength(longestDescription)),
			SimpleGrid(
				labelledField("Amount in euros", draft.AmountProblem,
					Input().Name(amountField).Value(draft.Amount).Placeholder("12.50")),
				labelledField("Day", draft.SpentProblem,
					Input().TypeDate().Name(spentField).Value(draft.Spent)),
				labelledField("Category", draft.CategoryProblem, category),
			).MinChildWidth(Rem(10)).Gap(4),
			Button(LuPlus(), Text("Record the expense")).TypeSubmit().VariantSolid().PaletteTeal(),
		).Gap(4).AlignStart(),
	).Action(string(LedgerRoute.Path())).MethodPost()
}

// labelledField is a labelled, required field around control, marked invalid with
// problem when there is one.
func labelledField(label string, problem string, control IsComponent) IsComponent {
	labelled := Field(
		FieldLabel(Text(label)),
		control,
		If(problem != "", FieldErrorText(FieldErrorIcon(), Text(problem))),
	).Required()
	if problem != "" {
		labelled = labelled.Invalid()
	}
	return labelled
}
