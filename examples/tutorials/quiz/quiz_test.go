package quiz

import (
	"strings"
	"testing"
)

// Every question has its right answer among its choices.
func TestQuestions(t *testing.T) {
	for number, question := range questions {
		if question.Right < 0 || question.Right >= len(question.Choices) {
			t.Errorf("question %d: right answer %d is not a choice", number+1, question.Right)
		}
	}
}

// Marking counts the right answers and marks missing ones wrong.
func TestMark(t *testing.T) {
	right := make([]int, len(questions))
	for index, question := range questions {
		right[index] = question.Right
	}
	if _, score := markAnswers(right); score != len(questions) {
		t.Errorf("all right: want %d, got %d", len(questions), score)
	}
	marked, score := markAnswers(right[:2])
	if score != 2 || marked[2].Given != -1 || marked[2].Correct {
		t.Errorf("two answers: want 2 right and the third unanswered, got %d, %+v", score, marked[2])
	}
	if _, score := markAnswers(append(right, 0, 0)); score != len(questions) {
		t.Errorf("extra answers: want them ignored, got %d", score)
	}
}

// The form carries the answers so far and goes on to the right page.
func TestAskQuestion(t *testing.T) {
	markup := strings.ReplaceAll(Render(askQuestion(QuestionAddress{Number: 3, Answers: []int{1, 2}})), `"`, "")
	for _, want := range []string{questions[2].Prompt, "type=hidden name=answer value=1", "type=hidden name=answer value=2", "action=/questions/4", "Question 3 of 5"} {
		if !strings.Contains(markup, want) {
			t.Errorf("question 3: want %q in %s", want, markup)
		}
	}
	last := strings.ReplaceAll(Render(askQuestion(QuestionAddress{Number: len(questions)})), `"`, "")
	if !strings.Contains(last, "action=/result") || !strings.Contains(last, "See my score") {
		t.Errorf("last question: want the form to go to the score, got %s", last)
	}
}

// The score page shows the score and every right answer.
func TestResult(t *testing.T) {
	markup := Render(result([]int{1, 0}))
	for _, want := range []string{"1/5", "Mercury", "The Sun", "Wrong", "Right"} {
		if !strings.Contains(markup, want) {
			t.Errorf("result: want %q", want)
		}
	}
}
