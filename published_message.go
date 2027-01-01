package gomix

import (
	"encoding/json"
	"sync"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/i18n"
)

// publishedMessage is a message on its way to a topic's subscribers. The
// sockets and streams among them encode it once for each language they
// speak, so a component is rendered once in each language however many
// send it, and JSON once for all. A message from another server, through
// a broker, comes encoded already.
type publishedMessage[Message any] struct {
	message Message
	// component tells whether the message is a component, or was one on
	// the server that published it.
	component bool
	// encodings are the message encoded so far, by language; the mutex is
	// held while they are read or one is made, so the message is rendered
	// by one goroutine at a time.
	mutex     sync.Mutex
	encodings map[i18n.Language]messageEncoding
	// remote is set for a message from another server, whose fallback is
	// its encoding in any language it does not come in; readable tells
	// whether it reads back into a Message, once reading has run.
	remote   bool
	fallback encodedMessage
	reading  sync.Once
	readable bool
}

// messageEncoding is a message encoded, or why it could not be.
type messageEncoding struct {
	encoded encodedMessage
	err     error
}

// newPublished is message on its way to a topic's subscribers.
func newPublished[Message any](message Message) *publishedMessage[Message] {
	_, component := any(message).(components.IsComponent)
	return &publishedMessage[Message]{
		message:   message,
		component: component,
		encodings: map[i18n.Language]messageEncoding{},
	}
}

// receivedPublished is a message from another server, encoded already: in
// the languages of translations, and as fallback in any other.
func receivedPublished[Message any](fallback encodedMessage, translations map[i18n.Language]encodedMessage, component bool) *publishedMessage[Message] {
	encodings := make(map[i18n.Language]messageEncoding, len(translations))
	for language, encoded := range translations {
		encodings[language] = messageEncoding{encoded: encoded}
	}
	return &publishedMessage[Message]{
		component: component,
		encodings: encodings,
		remote:    true,
		fallback:  fallback,
	}
}

// encode is the message as a socket or stream with rendering writes it,
// encoded the first time it is asked for in the rendering's language.
func (published *publishedMessage[Message]) encode(rendering messageRendering) (encodedMessage, error) {
	language := everyLanguage
	if published.component {
		language = rendering.language
	}
	published.mutex.Lock()
	defer published.mutex.Unlock()
	if encoding, found := published.encodings[language]; found {
		return encoding.encoded, encoding.err
	}
	if published.remote {
		return published.fallback, nil
	}
	encoded, err := rendering.encode(published.message)
	published.encodings[language] = messageEncoding{encoded: encoded, err: err}
	return encoded, err
}

// value is the message, read back from JSON when it came from another
// server, and whether there is one: a component from another server, or
// JSON that does not fit Message, has none.
func (published *publishedMessage[Message]) value() (Message, bool) {
	if !published.remote {
		return published.message, true
	}
	published.reading.Do(func() {
		published.readable = !published.component && json.Unmarshal(published.fallback.data, &published.message) == nil
	})
	return published.message, published.readable
}
