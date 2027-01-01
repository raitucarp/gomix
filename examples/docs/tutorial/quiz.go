package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   16,
		Slug:    "quiz",
		Title:   "Build a quiz",
		Summary: "One question per page, the answers carried in a typed address, steps, and a score at the end.",
		Icon:    func() IsComponent { return LuListChecks() },
		Content: quizTutorial,
	})
}

func quizTutorial() IsComponent {
	return Content(
		Headline("Build a quiz"),
		Lead("The night sky quiz asks five questions, one per page, and ends with a score and the right answers. The server remembers nothing between the pages: each page's address carries the answers given so far."),
		Paragraph("The finished code is the module examples/tutorials/quiz, a library package at the module root and a program in cmd/quiz."),
		CodeListing(SourceFile(QuizSource, "doc.go")),

		Subheading("1. The questions"),
		Paragraph("A question has its choices and the index of the right one. Choice turns an index back into text, with a dash for a question left unanswered."),
		CodeListing(SourceFile(QuizSource, "question.go")),
		CodeListing(SourceExcerpt(QuizSource, "questions.go", "questions")),

		Subheading("2. Answers in the address"),
		Paragraph("A typed route can read the query string as well as the path. QuestionAddress holds the question's number from the path, and every answer so far from the answer= parameters of the query; the query tag names the parameter, and a slice reads it as often as it is given."),
		CodeListing(SourceFile(QuizSource, "quiz_routes.go")),
		Paragraph("Keeping the answers in the address has a cost and a reward. Anyone can edit the address, so the score page must cope with any list of answers. In return every page has an address of its own: the back button returns to the previous question with its answers, and the score can be bookmarked or shared."),

		Subheading("3. Carry the answers forward"),
		Paragraph("A form sent with GET writes its fields into the query string of its action, replacing any query the action had. So each question's form carries the answers so far as hidden inputs, all named answer, before its own choices. The browser writes the fields in the order of the form, and the next page reads them in the order they were given."),
		CodeListing(SourceExcerpt(QuizSource, "carried_answers.go", "carriedAnswers")),
		Note("Input draws the inputs people see, and has no hidden type; a hidden input is written with HtmlInput, the element builder, since it is never drawn."),

		Subheading("4. Show the progress"),
		Paragraph("Steps shows a step for each question. DefaultStep sets the current step, counting from zero, and marks the steps before it complete. The server writes it into the page, so the steps are right before any script runs."),
		CodeListing(SourceExcerpt(QuizSource, "progress_steps.go", "progressSteps")),

		Subheading("5. Ask a question"),
		Paragraph("The page of the route reads its address. A number outside the quiz gets a way back to the start."),
		CodeListing(SourceExcerpt(QuizSource, "question_page.go", "questionPage")),
		Paragraph("The question is a Fieldset whose legend names a RadioGroup of choices. The radios share the answer name, and Required makes the browser ask for a choice before it sends the form; their values are the choices' indexes."),
		CodeListing(SourceExcerpt(QuizSource, "question_page.go", "askQuestion")),
		CodeListing(SourceExcerpt(QuizSource, "question_page.go", "nextAction")),
		preview(QuizAskQuestion(QuizQuestionAddress{Number: 3, Answers: []int{1, 2}})),

		Subheading("6. Mark the answers"),
		Paragraph("Marking walks the questions, not the answers, so an address with too few answers, or too many, is marked all the same."),
		CodeListing(SourceExcerpt(QuizSource, "score.go", "Marked")),
		CodeListing(SourceExcerpt(QuizSource, "score.go", "markAnswers")),

		Subheading("7. The score"),
		Paragraph("The score is a ProgressCircle whose maximum is the number of questions, beside a verdict. Each question follows in a Card with a badge for right or wrong and a DataList of the answer given, the right answer and why."),
		CodeListing(SourceExcerpt(QuizSource, "result_page.go", "result")),
		CodeListing(SourceExcerpt(QuizSource, "result_page.go", "markedCard")),
		preview(QuizResult([]int{1, 2, 0})),

		Subheading("8. Run it"),
		Paragraph("The start page links to the first question with a Button drawn as a link, since it goes to another page rather than doing something on this one."),
		CodeListing(SourceExcerpt(QuizSource, "start_page.go", "startPage")),
		CodeListing(SourceExcerpt(QuizSource, "routes.go", "Routes")),
		CodeListing(SourceFile(QuizSource, "cmd/quiz/main.go")),
		CodeListing(quizRunCommands),
		Paragraph("Answer a few questions and press the back button: the previous question comes back as you left it. Then edit the address of the score page by hand, and watch the marks change."),
	)
}
