package chat

import (
	"slices"
	"strings"
	"unicode"
)

// answer is what the assistant says to a question with one of keywords.
type answer struct {
	keywords []string
	text     string
}

// answers are everything the assistant knows, in the order it looks.
var answers = []answer{
	{[]string{"order", "where", "track", "tracking", "parcel", "package"},
		"Your order #1041 left our warehouse this morning. It should arrive tomorrow before noon, and the tracking link is in your confirmation email."},
	{[]string{"return", "returns", "refund", "exchange"},
		"You can return anything within 30 days. Pack it in its box, print the label from your account page, and we refund you as soon as it reaches us."},
	{[]string{"delivery", "shipping", "cost", "address"},
		"Delivery is free above €40 and €4.90 below. You can change the address until the parcel leaves the warehouse."},
	{[]string{"hello", "hi", "hey", "thanks", "thank"},
		"You are welcome! Is there anything else I can help you with?"},
}

// unknownQuestionAnswer is what the assistant says when no keyword
// matches.
const unknownQuestionAnswer = "I am only an example, so I know about orders, delivery and returns. Try asking where your order is."

// answerTo picks the answer to question by its words.
func answerTo(question string) string {
	words := strings.FieldsFunc(strings.ToLower(question), func(letter rune) bool {
		return !unicode.IsLetter(letter)
	})
	for _, candidate := range answers {
		for _, keyword := range candidate.keywords {
			if slices.Contains(words, keyword) {
				return candidate.text
			}
		}
	}
	return unknownQuestionAnswer
}
