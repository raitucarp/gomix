package gomix

import "sync"

// Topic passes the messages published to it to everyone subscribed, such
// as the sockets of everyone in a chat room. Publish never waits: each
// socket that joined sends the message in its own time.
type Topic[Message any] struct {
	lock        sync.Locker
	subscribers map[*subscriber[Message]]struct{}
	// family and key are the Topics the topic belongs to, if any, and its
	// key there.
	family *topicFamily[Message]
	key    any
}

// subscriber is what a topic hands its messages to.
type subscriber[Message any] struct {
	deliver func(*publishedMessage[Message])
}

// publishedMessage is a message on its way to a topic's subscribers. The
// sockets and streams among them encode it once for all of them, so a component is
// rendered once however many send it.
type publishedMessage[Message any] struct {
	message Message
	once    sync.Once
	encoded encodedMessage
	err     error
}

// encode is the message as a socket or stream writes it, encoded the first time it
// is asked for.
func (published *publishedMessage[Message]) encode(rendering messageRendering) (encodedMessage, error) {
	published.once.Do(func() {
		published.encoded, published.err = rendering.encode(published.message)
	})
	return published.encoded, published.err
}

// topicFamily holds the topics of a Topics that have subscribers, by key.
type topicFamily[Message any] struct {
	mutex  sync.Mutex
	topics map[any]*Topic[Message]
}

// NewTopic makes a topic of Message.
func NewTopic[Message any]() *Topic[Message] {
	return &Topic[Message]{lock: &sync.Mutex{}, subscribers: map[*subscriber[Message]]struct{}{}}
}

// Publish passes message to everyone subscribed now. A message must not
// change once it is published: the sockets that joined send it later.
func (topic *Topic[Message]) Publish(message Message) {
	topic.lock.Lock()
	defer topic.lock.Unlock()
	published := &publishedMessage[Message]{message: message}
	for subscribed := range topic.current().subscribers {
		subscribed.deliver(published)
	}
}

// Subscribe passes deliver every message published from now, until leave
// is called. deliver must not wait; Socket.Join subscribes a socket.
func (topic *Topic[Message]) Subscribe(deliver func(Message)) (leave func()) {
	return topic.subscribe(func(published *publishedMessage[Message]) {
		deliver(published.message)
	})
}

// subscribe passes deliver every message published from now, as it is on
// its way, until leave is called.
func (topic *Topic[Message]) subscribe(deliver func(*publishedMessage[Message])) (leave func()) {
	topic.lock.Lock()
	defer topic.lock.Unlock()
	target := topic.current()
	if target.family != nil {
		target.family.topics[target.key] = target
	}
	subscribed := &subscriber[Message]{deliver: deliver}
	target.subscribers[subscribed] = struct{}{}
	var once sync.Once
	return func() {
		once.Do(func() {
			topic.lock.Lock()
			defer topic.lock.Unlock()
			delete(target.subscribers, subscribed)
			if target.family != nil && len(target.subscribers) == 0 && target.family.topics[target.key] == target {
				delete(target.family.topics, target.key)
			}
		})
	}
}

// Subscribers is how many are subscribed now.
func (topic *Topic[Message]) Subscribers() int {
	topic.lock.Lock()
	defer topic.lock.Unlock()
	return len(topic.current().subscribers)
}

// current is the topic that stands for this one: itself, or the topic its
// Topics holds for its key, when another took the key after this one was
// let go of. The lock is held.
func (topic *Topic[Message]) current() *Topic[Message] {
	if topic.family == nil {
		return topic
	}
	if held, found := topic.family.topics[topic.key]; found {
		return held
	}
	return topic
}

// Topics is a topic of Message for each key, such as one for each chat
// room. A key's topic is held while it has subscribers and let go of when
// the last one leaves, so keys that come and go cost nothing.
type Topics[Key comparable, Message any] struct {
	family *topicFamily[Message]
}

// NewTopics makes topics of Message, one for each Key.
func NewTopics[Key comparable, Message any]() *Topics[Key, Message] {
	return &Topics[Key, Message]{family: &topicFamily[Message]{topics: map[any]*Topic[Message]{}}}
}

// Of is the topic of key.
func (topics *Topics[Key, Message]) Of(key Key) *Topic[Message] {
	topics.family.mutex.Lock()
	defer topics.family.mutex.Unlock()
	if topic, found := topics.family.topics[key]; found {
		return topic
	}
	return &Topic[Message]{
		lock:        &topics.family.mutex,
		subscribers: map[*subscriber[Message]]struct{}{},
		family:      topics.family,
		key:         key,
	}
}

// Publish passes message to everyone subscribed to key's topic now.
func (topics *Topics[Key, Message]) Publish(key Key, message Message) {
	topics.Of(key).Publish(message)
}

// Keys is how many keys have a topic with subscribers now.
func (topics *Topics[Key, Message]) Keys() int {
	topics.family.mutex.Lock()
	defer topics.family.mutex.Unlock()
	return len(topics.family.topics)
}
