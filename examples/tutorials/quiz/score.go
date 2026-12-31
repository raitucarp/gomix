package quiz

// Marked is a question with the answer given to it, and whether it was
// right. A question with no answer is marked wrong.
type Marked struct {
	Question Question
	Given    int
	Correct  bool
}

// markAnswers marks every question against answers and counts the right
// ones. answers may be short, or long, if the address was edited by hand;
// the questions decide what is marked.
func markAnswers(answers []int) ([]Marked, int) {
	marked := make([]Marked, 0, len(questions))
	score := 0
	for index, question := range questions {
		given := -1
		if index < len(answers) {
			given = answers[index]
		}
		correct := given == question.Right
		if correct {
			score++
		}
		marked = append(marked, Marked{Question: question, Given: given, Correct: correct})
	}
	return marked, score
}
