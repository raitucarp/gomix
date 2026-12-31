package quiz

// AskQuestion is a question's page at address, for showing it elsewhere,
// as the documentation does.
func AskQuestion(address QuestionAddress) IsComponent {
	return askQuestion(address)
}

// Result is the score page for answers.
func Result(answers []int) IsComponent {
	return result(answers)
}
