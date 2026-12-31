package chat

import (
	"strings"
	"testing"
	"time"
)

func TestAnswerToPicksTheAnswerByAWordOfTheQuestion(t *testing.T) {
	if got := answerTo("Where is my ORDER?"); !strings.Contains(got, "#1041") {
		t.Errorf("a question about an order gets %q", got)
	}
	if got := answerTo("Is shipping free?"); !strings.Contains(got, "€40") {
		t.Errorf("a question about shipping gets %q", got)
	}
	if got := answerTo("ship it"); got != unknownQuestionAnswer {
		t.Errorf("a word that only contains a keyword matched: %q", got)
	}
}

func TestAnAnswerIsWrittenWordByWord(t *testing.T) {
	sentAt := time.Date(2027, time.January, 1, 9, 0, 0, 0, time.UTC)
	answer := message{from: assistant, text: "one two three four", sentAt: sentAt}
	if text, finished := answer.writtenBy(sentAt.Add(-time.Second)); text != "one " || finished {
		t.Errorf("before it is sent, the answer shows %q, finished %v", text, finished)
	}
	if text, finished := answer.writtenBy(sentAt.Add(250 * time.Millisecond)); text != "one two " || finished {
		t.Errorf("a quarter of a second in, the answer shows %q, finished %v", text, finished)
	}
	if text, finished := answer.writtenBy(sentAt.Add(time.Second)); text != answer.text || !finished {
		t.Errorf("a second in, the answer shows %q, finished %v", text, finished)
	}
	question := message{from: visitor, text: "Hello there", sentAt: sentAt}
	if text, finished := question.writtenBy(sentAt.Add(-time.Hour)); text != question.text || !finished {
		t.Errorf("the visitor's message is not whole: %q", text)
	}
}

func TestSendingAQuestionReturnsItAndATypingIndicator(t *testing.T) {
	now := time.Now()
	question := support.add(visitor, "Where is my order?", now)
	html := messageView(question, now).Element().Render()
	if !strings.Contains(html, `data-direction="outgoing"`) || !strings.Contains(html, "Where is my order?") {
		t.Errorf("the visitor's message is not outgoing:\n%s", html)
	}
	answer := support.add(assistant, answerTo(question.text), now)
	if html := messageView(answer, now).Element().Render(); !strings.Contains(html, "hx-get=\"/fragments/answers/") || !strings.Contains(html, `aria-busy="true"`) {
		t.Errorf("an answer being written does not ask for the rest of itself:\n%s", html)
	}
	if html := messageView(answer, now.Add(time.Minute)).Element().Render(); strings.Contains(html, "hx-get") || strings.Contains(html, "aria-busy") {
		t.Errorf("a finished answer still asks for more:\n%s", html)
	}
}
