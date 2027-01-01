package booking

import "strconv"

// BookingForm asks for a kind of ticket, how many seats, a name and an
// email address, showing again what was typed and a problem beside each
// bad field. It posts to the event's own page.
func BookingForm(event Event, draft Draft) IsComponent {
	choices := make([]*RadioCardRootComponent, len(tiers))
	for index, tier := range tiers {
		choices[index] = RadioCard(
			RadioCardLabel(Text(tier.Name+" · "+tier.Price.String())),
			RadioCardDescription(Text(tier.Who)),
		).Value(tier.Code)
	}
	kinds := RadioCardGroup(choices...).Name(tierField).DefaultValue(draft.TierCode).Required()
	if draft.TierProblem != "" {
		kinds = kinds.Invalid()
	}
	return Form(
		Stack(
			labelledField("Ticket", draft.TierProblem, kinds),
			labelledField("Seats, up to "+strconv.Itoa(mostSeats), draft.SeatsProblem,
				Input().TypeNumber().Name(seatsField).Value(draft.SeatsText).Required().Component().W(24)),
			labelledField("Name", draft.NameProblem,
				Input().Name(nameField).Value(draft.Name).Required().AutoComplete("name")),
			labelledField("Email", draft.EmailProblem,
				Input().TypeEmail().Name(emailField).Value(draft.Email).Required().AutoComplete("email")),
			Button(Text("Book"), LuTicket()).TypeSubmit().PaletteTeal(),
		).Gap(4).AlignStart(),
	).Action(EventRoute.Href(EventAddress{Slug: event.Slug})).MethodPost()
}

// labelledField is a labelled field around control, marked invalid with
// problem when there is one.
func labelledField(label string, problem string, control IsComponent) IsComponent {
	labelled := Field(
		FieldLabel(Text(label)),
		control,
		If(problem != "", FieldErrorText(FieldErrorIcon(), Text(problem))),
	)
	if problem != "" {
		labelled = labelled.Invalid()
	}
	return labelled
}
