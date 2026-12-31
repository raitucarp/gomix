package poll

// ballotPage asks the question. The ballot is a native form: the browser
// sends the chosen card's value to the results page with POST, so voting
// needs no script.
func ballotPage(page *Page) IsComponent {
	return Stack(
		Heading(Text(question)).Size2xl(),
		ballot(),
	).Gap(6)
}

// ballot is the form: one radio card per answer, and a button to vote.
// Required makes the browser ask for a choice before it sends the form.
func ballot() IsComponent {
	cards := make([]*RadioCardRootComponent, 0, len(answers))
	for _, answer := range answers {
		cards = append(cards, RadioCard(
			RadioCardLabel(Text(answer.Name)),
			RadioCardDescription(Text(answer.Description)),
		).Value(string(answer.Choice)))
	}
	return Form(
		Fieldset(
			FieldsetLegend(Text("Pick one")),
			RadioCardGroup(cards...).Name(choiceField).Required(),
		),
		Button(Text("Vote")).TypeSubmit().VariantSolid().PaletteTeal(),
	).Action(string(resultsPath)).MethodPost()
}
