package gomix

import (
	"encoding/json"
	"sync"
)

// publishedMessage is a message on its way to a topic's subscribers. The
// sockets and streams among them encode it once for all of them, so a
// component is rendered once however many send it. A message from
// another server, through a broker, comes encoded already.
type publishedMessage[Message any] struct {
	message Message
	once    sync.Once
	encoded encodedMessage
	err     error
	// remote is set for a message from another server, and component for
	// one that was a component there; readable tells whether it reads
	// back into a Message, once reading has run.
	remote    bool
	component bool
	reading   sync.Once
	readable  bool
}

// receivedPublished is a message from another server, encoded already.
func receivedPublished[Message any](encoded encodedMessage, component bool) *publishedMessage[Message] {
	published := &publishedMessage[Message]{encoded: encoded, remote: true, component: component}
	published.once.Do(func() {})
	return published
}

// encode is the message as a socket or stream writes it, encoded the
// first time it is asked for.
func (published *publishedMessage[Message]) encode(rendering messageRendering) (encodedMessage, error) {
	published.once.Do(func() {
		published.encoded, published.err = rendering.encode(published.message)
	})
	return published.encoded, published.err
}

// value is the message, read back from JSON when it came from another
// server, and whether there is one: a component from another server, or
// JSON that does not fit Message, has none.
func (published *publishedMessage[Message]) value() (Message, bool) {
	if !published.remote {
		return published.message, true
	}
	published.reading.Do(func() {
		published.readable = !published.component && json.Unmarshal(published.encoded.data, &published.message) == nil
	})
	return published.message, published.readable
}
