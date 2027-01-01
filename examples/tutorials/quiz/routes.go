package quiz

// Routes are the quiz's web parameters: the layout, the browser side of
// the components (Use), the start, a page for every question and the
// score.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Night sky quiz"),
		Layout(layout()),
		WebAddons(Use()),
		PageAt(startPath, PageTitle("Start"), PageComponent(startPage)),
		PageAt(QuestionRoute.Path(), PageTitle("Question {number}"), PageComponent(questionPage)),
		PageAt(ResultRoute.Path(), PageTitle("Your score"), PageComponent(resultPage)),
	}
}
