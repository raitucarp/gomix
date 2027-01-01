package quiz

import "strconv"

// carriedAnswers are the answers given so far, as hidden inputs, written
// before the question's own choices. When the form is sent, the browser
// adds them to the address first and the new answer last, so the next page
// receives every answer in order. The server keeps nothing between pages.
func carriedAnswers(answers []int) []IsComponent {
	inputs := make([]IsComponent, 0, len(answers))
	for _, answer := range answers {
		inputs = append(inputs, HtmlInput().Type(HiddenInputType).Name(answerField).Value(strconv.Itoa(answer)))
	}
	return inputs
}
