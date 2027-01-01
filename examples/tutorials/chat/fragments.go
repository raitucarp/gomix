package chat

import (
	"strings"
	"time"
)

// messageField is the name the composer sends the visitor's text under.
const messageField = "text"

// sendPath is where the composer sends a message.
const sendPath = FragmentPath("/fragments/messages")

// AnswerAddress is the address of an answer: the identifier of its
// message.
type AnswerAddress struct {
	Message int `route:"message"`
}

// AnswerRoute is where an answer being written asks for the rest of
// itself.
var AnswerRoute = NewRoute[AnswerAddress]("/fragments/answers/{message}")

// thinkingTime is how long the assistant shows that it is typing before
// its answer starts.
const thinkingTime = 900 * time.Millisecond

// sendFragment keeps the visitor's message and the assistant's answer,
// and returns what htmx adds to the end of the log: the visitor's message
// and the typing indicator, which asks for the answer once the assistant
// has had time to think.
func sendFragment(fragment *Fragment) IsComponent {
	text := strings.TrimSpace(fragment.Request().FormValue(messageField))
	if text == "" {
		return Text("")
	}
	now := time.Now()
	question := support.add(visitor, text, now)
	answer := support.add(assistant, answerTo(text), now.Add(thinkingTime))

	typing := Htmx(ChatTypingIndicator(assistantName).Avatar(assistantAvatar())).
		Get(AnswerRoute.Href(AnswerAddress{Message: answer.id})).
		TriggerWith(HtmxOn(HtmxLoad).Delay(thinkingTime)).
		Swap(HtmxSwapOuterHTML)
	return HtmlFragment(messageView(question, now), typing)
}

// answerFragment returns as much of an answer as is written by now.
func answerFragment(fragment *Fragment) IsComponent {
	address, err := AnswerRoute.Address(fragment)
	if err != nil {
		return Text("")
	}
	answer, found := support.find(address.Message)
	if !found {
		return Text("")
	}
	return messageView(answer, time.Now())
}
