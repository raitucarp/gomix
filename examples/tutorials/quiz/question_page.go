package quiz

import (
	"fmt"
	"strconv"
)

// questionPage asks the question its address names, carrying the answers
// so far.
func questionPage(page *Page) IsComponent {
	address, err := QuestionRoute.Address(page)
	if err != nil || address.Number < 1 || address.Number > len(questions) {
		return Stack(
			Heading(Text("There is no such question")).Size2xl(),
			Link(Text("Start the quiz")).Href(string(startPath)),
		).Gap(4)
	}
	return askQuestion(address)
}

// askQuestion is a question's page: the steps, then a form with the
// question's choices that goes on to the next question, or to the score
// after the last. The form is sent with GET, so every page of the quiz
// has an address that the back button and a bookmark return to.
func askQuestion(address QuestionAddress) IsComponent {
	index := address.Number - 1
	question := questions[index]
	choices := make([]*RadioRootComponent, 0, len(question.Choices))
	for choice, text := range question.Choices {
		choices = append(choices, Radio(Text(text)).Value(strconv.Itoa(choice)))
	}
	fields := append(carriedAnswers(address.Answers),
		Fieldset(
			FieldsetLegend(Heading(Text(question.Prompt)).SizeLarge()),
			RadioGroup(choices...).Name(answerField).Required(),
		),
		Button(Text(nextLabel(address.Number))).TypeSubmit().VariantSolid().PaletteTeal(),
	)
	return Stack(
		progressSteps(index),
		StyledText(Text(fmt.Sprintf("Question %d of %d", address.Number, len(questions)))).ToneMuted(),
		Form(fields...).Action(nextAction(address.Number)).MethodGet(),
	).Gap(6)
}

// nextAction is where the form goes: the next question, or the score. The
// answers are not written here: a GET form replaces the query string of
// its action with its own fields.
func nextAction(number int) string {
	if number == len(questions) {
		return ResultRoute.Href(ResultAddress{})
	}
	return QuestionRoute.Href(QuestionAddress{Number: number + 1})
}

// nextLabel names the button: the last question shows the score.
func nextLabel(number int) string {
	if number == len(questions) {
		return "See my score"
	}
	return "Next question"
}
