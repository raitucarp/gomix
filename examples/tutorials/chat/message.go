package chat

import (
	"strings"
	"time"
)

// sender is who wrote a message.
type sender int

const (
	// visitor is the person on the site.
	visitor sender = iota
	// assistant is Northwind's support assistant, which answers.
	assistant
)

// message is one message of the conversation.
type message struct {
	id     int
	from   sender
	text   string
	sentAt time.Time
}

// wordsPerSecond is how fast the assistant writes.
const wordsPerSecond = 10

// writtenBy returns as much of the message as is written at now, and
// whether it is finished. The visitor's messages arrive whole; the
// assistant's are written word by word from the time they are sent.
func (message message) writtenBy(now time.Time) (string, bool) {
	if message.from == visitor {
		return message.text, true
	}
	words := strings.SplitAfter(message.text, " ")
	count := max(1, int(now.Sub(message.sentAt).Seconds()*wordsPerSecond))
	if count >= len(words) {
		return message.text, true
	}
	return strings.Join(words[:count], ""), false
}
