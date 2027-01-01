package gomix

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/i18n"
)

// brokerPublishTimeout is how long a broker may take to take a message.
const brokerPublishTimeout = 10 * time.Second

// SharedTopic is a topic, or the topics of a Topics, that ShareTopics
// shares under a subject: Topic.Shared and Topics.Shared make one.
type SharedTopic struct {
	subject string
	share   func(link *topicLink)
}

// ShareTopics shares topics with the app's other servers through broker:
// what is published to a shared topic on one server reaches its
// subscribers on every server, such as the sockets of a chat room open on
// any of them. Give each topic the same subject on every server.
//
//	var rooms = NewTopics[int, ChatEvent]()
//
//	App(
//		ShareTopics(redisBroker, rooms.Shared("rooms")),
//		WebSocket(SocketAt(RoomSocketRoute, chat)),
//	)
//
// A message crosses the broker as JSON, and a component as its markup,
// rendered on the server that published it once in each language the site
// speaks, so a socket or stream on any server sends it in the language of
// the page that opened it.
func ShareTopics(broker Broker, topics ...SharedTopic) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			for _, topic := range topics {
				topic.share(&topicLink{app: app, broker: broker, subject: topic.subject})
			}
		}
	}
}

// Shared is the topic shared under subject, for ShareTopics.
func (topic *Topic[Message]) Shared(subject string) SharedTopic {
	return SharedTopic{subject: subject, share: func(link *topicLink) {
		topic.lock.Lock()
		topic.link = link
		listen := topic.claimListening()
		topic.lock.Unlock()
		listen()
	}}
}

// Shared is the topics shared for ShareTopics, each key's under the
// subject and the key, such as "rooms.42".
func (topics *Topics[Key, Message]) Shared(subject string) SharedTopic {
	return SharedTopic{subject: subject, share: func(link *topicLink) {
		topics.family.mutex.Lock()
		topics.family.link = link
		var listening []func()
		for _, topic := range topics.family.topics {
			listening = append(listening, topic.claimListening())
		}
		topics.family.mutex.Unlock()
		for _, listen := range listening {
			listen()
		}
	}}
}

// topicLink is what shares a topic: the app, whose rendering the messages
// published on this server take, the broker, and the subject.
type topicLink struct {
	app     *Application
	broker  Broker
	subject string
}

// brokerEnvelope is a published message as it crosses the broker: encoded
// as sockets and streams send it, JSON once and a component in the
// publishing server's default language, with its translations into each
// of the server's other languages. A server sends a component in a
// language the envelope lacks as it is in the default.
type brokerEnvelope struct {
	brokerEncoding
	Component    bool                             `json:"component,omitempty"`
	Translations map[i18n.Language]brokerEncoding `json:"translations,omitempty"`
}

// brokerEncoding is a message encoded as sockets and streams send it.
type brokerEncoding struct {
	Data      string `json:"data"`
	Styles    string `json:"styles,omitempty"`
	StylesKey uint64 `json:"stylesKey,omitempty"`
}

// brokerEncodingOf is encoded as it crosses the broker.
func brokerEncodingOf(encoded encodedMessage) brokerEncoding {
	return brokerEncoding{Data: string(encoded.data), Styles: encoded.styles, StylesKey: encoded.stylesKey}
}

// encodedMessage is the encoding as sockets and streams send it.
func (encoding brokerEncoding) encodedMessage() encodedMessage {
	return encodedMessage{data: []byte(encoding.Data), styles: encoding.Styles, stylesKey: encoding.StylesKey}
}

// sharing is the link that shares the topic, with its subject, or nil. The
// lock is held.
func (topic *Topic[Message]) sharing() (*topicLink, string) {
	if topic.family == nil {
		if topic.link == nil {
			return nil, ""
		}
		return topic.link, topic.link.subject
	}
	if topic.family.link == nil {
		return nil, ""
	}
	return topic.family.link, fmt.Sprintf("%s.%v", topic.family.link.subject, topic.key)
}

// claimListening claims the subscription to the broker that a shared
// topic with subscribers needs, and is what makes it, to call without the
// lock. The lock is held.
func (topic *Topic[Message]) claimListening() (listen func()) {
	link, subject := topic.sharing()
	if link == nil || topic.unlink != nil || topic.listening || len(topic.subscribers) == 0 {
		return func() {}
	}
	topic.listening = true
	return func() { topic.listen(link, subject) }
}

// listen subscribes the topic to its subject, keeping the subscription if
// it still has subscribers and no other subscription.
func (topic *Topic[Message]) listen(link *topicLink, subject string) {
	unsubscribe, err := link.broker.Subscribe(subject, topic.receive)
	topic.lock.Lock()
	topic.listening = false
	if err != nil {
		topic.lock.Unlock()
		log.Printf("gomix: topic %s: the broker did not subscribe: %v", subject, err)
		return
	}
	if topic.unlink == nil && len(topic.subscribers) > 0 {
		topic.unlink, unsubscribe = unsubscribe, nil
	}
	topic.lock.Unlock()
	if unsubscribe != nil {
		unsubscribe()
	}
}

// receive hands a message from the broker to the topic's subscribers.
func (topic *Topic[Message]) receive(payload []byte) {
	var envelope brokerEnvelope
	if err := json.Unmarshal(payload, &envelope); err != nil {
		log.Printf("gomix: a message from the broker cannot be read: %v", err)
		return
	}
	translations := make(map[i18n.Language]encodedMessage, len(envelope.Translations))
	for language, encoding := range envelope.Translations {
		translations[language] = encoding.encodedMessage()
	}
	published := receivedPublished[Message](envelope.encodedMessage(), translations, envelope.Component)
	topic.lock.Lock()
	defer topic.lock.Unlock()
	topic.deliver(published)
}

// publishShared hands message to the broker under subject, encoded with
// the app's rendering: JSON once, and a component once in each of the
// site's languages.
func publishShared[Message any](link *topicLink, subject string, message Message) {
	rendering := link.app.messageRendering()
	encoded, err := rendering.encode(message)
	if err != nil {
		log.Printf("gomix: topic %s: a message cannot be published: %v", subject, err)
		return
	}
	envelope := brokerEnvelope{brokerEncoding: brokerEncodingOf(encoded)}
	if component, isComponent := any(message).(components.IsComponent); isComponent {
		envelope.Component = true
		if others := rendering.languages[1:]; len(others) > 0 {
			envelope.Translations = make(map[i18n.Language]brokerEncoding, len(others))
			for _, language := range others {
				envelope.Translations[language] = brokerEncodingOf(rendering.in(language).encodeComponent(component))
			}
		}
	}
	payload, err := json.Marshal(envelope)
	if err != nil {
		log.Printf("gomix: topic %s: a message cannot be published: %v", subject, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), brokerPublishTimeout)
	defer cancel()
	if err := link.broker.Publish(ctx, subject, payload); err != nil {
		log.Printf("gomix: topic %s: the broker did not take a message: %v", subject, err)
	}
}
