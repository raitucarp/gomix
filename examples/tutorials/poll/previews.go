package poll

// Ballot is the poll's form, for showing it elsewhere, as the
// documentation does.
func Ballot() IsComponent {
	return ballot()
}

// ResultsPreview is the results page with a few votes in, counted in a
// ballot box of its own so the poll's real count is left alone.
func ResultsPreview() IsComponent {
	box := NewBallotBox()
	for choice, votes := range map[Choice]int{ChoiceLisbon: 5, ChoiceKyoto: 8, ChoiceReykjavik: 3, ChoiceOaxaca: 4} {
		for range votes {
			box.Cast(choice)
		}
	}
	return results(box, Counted)
}
