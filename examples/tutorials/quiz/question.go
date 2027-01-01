package quiz

// Question is one question of the quiz: what it asks, the choices, the
// index of the right choice, and a line that explains it, shown with the
// score.
type Question struct {
	Prompt      string
	Choices     []string
	Right       int
	Explanation string
}

// Choice is the text of the choice at index, or a dash for an index the
// question does not have, such as a question left unanswered.
func (question Question) Choice(index int) string {
	if index < 0 || index >= len(question.Choices) {
		return "—"
	}
	return question.Choices[index]
}
