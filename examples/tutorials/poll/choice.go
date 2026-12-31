package poll

// Choice is one answer to the poll's question. Each answer is a constant,
// so a misspelt choice is a compile error rather than a lost vote.
type Choice string

const (
	ChoiceLisbon    Choice = "lisbon"
	ChoiceKyoto     Choice = "kyoto"
	ChoiceReykjavik Choice = "reykjavik"
	ChoiceOaxaca    Choice = "oaxaca"
)

// Answer is a choice as the ballot shows it: its value, a name and a line
// about it.
type Answer struct {
	Choice      Choice
	Name        string
	Description string
}

// question is what the poll asks.
const question = "Where should the spring offsite be?"

// answers are the poll's answers, in the order the ballot lists them.
var answers = []Answer{
	{Choice: ChoiceLisbon, Name: "Lisbon", Description: "Trams, tiles and custard tarts by the river."},
	{Choice: ChoiceKyoto, Name: "Kyoto", Description: "Temples at dawn and gardens after the rain."},
	{Choice: ChoiceReykjavik, Name: "Reykjavík", Description: "Hot springs, long evenings and the northern sky."},
	{Choice: ChoiceOaxaca, Name: "Oaxaca", Description: "Markets, mountains and seven kinds of mole."},
}

// answerOf finds the answer a form sent. A value the poll does not offer
// is not found, however it reached the server.
func answerOf(value string) (Answer, bool) {
	for _, answer := range answers {
		if string(answer.Choice) == value {
			return answer, true
		}
	}
	return Answer{}, false
}
