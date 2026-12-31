package quiz

// QuestionAddress is the address of a question: its number, counted from
// one, and the answers given so far, in the query string. The answers are
// the indexes of the chosen choices: /questions/3?answer=1&answer=2 is the
// third question after choosing the second choice, then the third.
type QuestionAddress struct {
	Number  int   `route:"number"`
	Answers []int `query:"answer"`
}

// QuestionRoute is the page of every question.
var QuestionRoute = NewRoute[QuestionAddress]("/questions/{number}")

// ResultAddress is the address of the score: every answer, in the query
// string.
type ResultAddress struct {
	Answers []int `query:"answer"`
}

// ResultRoute is the page of the score.
var ResultRoute = NewRoute[ResultAddress]("/result")

// answerField is the name of every answer the forms send, so the browser
// writes them all as answer= in the query string, in the order they
// appear in the form.
const answerField = "answer"

// startPath is the page that introduces the quiz.
const startPath LocationPath = "/"
