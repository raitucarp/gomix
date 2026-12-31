package quiz

import "fmt"

// startPage introduces the quiz and links to the first question.
func startPage(page *Page) IsComponent {
	return Stack(
		Heading(Text("How well do you know the night sky?")).Size3xl(),
		StyledText(Text(fmt.Sprintf("%d questions, one at a time. Your score and the right answers come at the end.", len(questions)))).SizeLarge().ToneMuted(),
		Button(Text("Start the quiz")).AsLink(QuestionRoute.Href(QuestionAddress{Number: 1})).VariantSolid().PaletteTeal(),
	).Gap(6).AlignStart()
}
