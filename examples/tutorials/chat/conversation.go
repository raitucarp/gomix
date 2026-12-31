package chat

import (
	"sync"
	"time"
)

// conversation is the messages of a conversation, oldest first.
type conversation struct {
	mutex    sync.Mutex
	messages []message
}

// support is the one conversation the example keeps, in memory, shared by
// every visitor. A real app keeps one per visitor, in a database.
var support = &conversation{messages: []message{{
	id:     1,
	from:   assistant,
	text:   "Hi! I am Northwind's assistant. Ask me where your order is, about delivery, or about returns.",
	sentAt: time.Now().Add(-time.Minute),
}}}

// add appends a message from sender, sent at sentAt, and returns it.
func (conversation *conversation) add(from sender, text string, sentAt time.Time) message {
	conversation.mutex.Lock()
	defer conversation.mutex.Unlock()
	added := message{id: len(conversation.messages) + 1, from: from, text: text, sentAt: sentAt}
	conversation.messages = append(conversation.messages, added)
	return added
}

// all returns a copy of the messages.
func (conversation *conversation) all() []message {
	conversation.mutex.Lock()
	defer conversation.mutex.Unlock()
	return append([]message(nil), conversation.messages...)
}

// find returns the message with identifier, if there is one.
func (conversation *conversation) find(identifier int) (message, bool) {
	conversation.mutex.Lock()
	defer conversation.mutex.Unlock()
	if identifier < 1 || identifier > len(conversation.messages) {
		return message{}, false
	}
	return conversation.messages[identifier-1], true
}
