package quiz

import "fmt"

// resultPage marks the answers in its address and shows the score.
func resultPage(page *Page) IsComponent {
	address, _ := ResultRoute.Address(page)
	return result(address.Answers)
}

// result is the score as a ring, a line that says it in words, and a card
// for each question with the answer given and the right one.
func result(answers []int) IsComponent {
	marked, score := markAnswers(answers)
	cards := make([]IsComponent, 0, len(marked))
	for number, question := range marked {
		cards = append(cards, markedCard(number+1, question))
	}
	return Stack(
		progressSteps(len(questions)),
		Stack(
			ProgressCircle(ProgressCircleValueText(Text(fmt.Sprintf("%d/%d", score, len(questions))))).
				Max(float64(len(questions))).Value(float64(score)).SizeLarge().PaletteTeal().AriaLabel("Score"),
			Heading(Text(verdict(score))).SizeExtraLarge(),
		).DirectionRow().Gap(5).AlignCenter(),
		Stack(cards...).Gap(4),
		Link(Text("Try again")).Href(string(startPath)),
	).Gap(8)
}

// markedCard shows one question as it was answered: a badge says whether
// the answer was right, and the explanation follows.
func markedCard(number int, marked Marked) IsComponent {
	badge := Badge(Text("Right")).PaletteGreen()
	if !marked.Correct {
		badge = Badge(Text("Wrong")).PaletteRed()
	}
	return Card(
		CardHeader(
			Stack(
				CardTitle(Text(fmt.Sprintf("%d. %s", number, marked.Question.Prompt))),
				badge,
			).DirectionRow().JustifyBetween().AlignStart().Gap(3),
		),
		CardBody(DataList(
			DataListItem(DataListItemLabel(Text("Your answer")), DataListItemValue(Text(marked.Question.Choice(marked.Given)))),
			DataListItem(DataListItemLabel(Text("Right answer")), DataListItemValue(Text(marked.Question.Choice(marked.Question.Right)))),
			DataListItem(DataListItemLabel(Text("Why")), DataListItemValue(Text(marked.Question.Explanation))),
		).OrientationHorizontal()),
	)
}

// verdict sums the score up in words.
func verdict(score int) string {
	switch {
	case score == len(questions):
		return "A perfect score: you know your sky."
	case score*2 >= len(questions):
		return "Well done: more right than wrong."
	default:
		return "A good start: the sky is big."
	}
}
