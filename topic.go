package gomix

import "sync"

// Topic passes the messages published to it to everyone subscribed, such
// as the sockets of everyone in a chat room. Publish never waits: each
// socket that joined sends the message in its own time. A topic reaches
// the subscribers of one server, unless ShareTopics shares it through a
// Broker with the app's other servers.
type Topic[Message any] struct {
	lock        sync.Locker
	subscribers map[*subscriber[Message]]struct{}
	// family and key are the Topics the topic belongs to, if any, and its
	// key there.
	family *topicFamily[Message]
	key    any
	// link shares a topic of its own through a broker; unlink ends the
	// broker's deliveries to the topic, shared alone or in a family, and
	// listening is set while the subscription is being made.
	link      *topicLink
	unlink    func()
	listening bool
}

// subscriber is what a topic hands its messages to.
type subscriber[Message any] struct {
	deliver func(*publishedMessage[Message])
}

// topicFamily holds the topics of a Topics that have subscribers, by key,
// and the link that shares them, if they are shared.
type topicFamily[Message any] struct {
	mutex  sync.Mutex
	topics map[any]*Topic[Message]
	link   *topicLink
}

// NewTopic makes a topic of Message.
func NewTopic[Message any]() *Topic[Message] {
	return &Topic[Message]{lock: &sync.Mutex{}, subscribers: map[*subscriber[Message]]struct{}{}}
}

// Publish passes message to everyone subscribed now. A message must not
// change once it is published: the sockets that joined send it later. A
// shared topic hands the message to its broker, which passes it to every
// server's subscribers, this server's too; Publish waits for the broker
// to take it.
func (topic *Topic[Message]) Publish(message Message) {
	topic.lock.Lock()
	link, subject := topic.sharing()
	if link == nil {
		defer topic.lock.Unlock()
		topic.current().deliver(&publishedMessage[Message]{message: message})
		return
	}
	topic.lock.Unlock()
	publishShared(link, subject, message)
}

// deliver hands published to every subscriber. The lock is held.
func (topic *Topic[Message]) deliver(published *publishedMessage[Message]) {
	for subscribed := range topic.subscribers {
		subscribed.deliver(published)
	}
}

// Subscribe passes deliver every message published from now, until leave
// is called. deliver must not wait; Socket.Join subscribes a socket. From
// other servers, a shared topic's messages come read back from JSON, and
// a topic of components, whose markup goes to sockets and streams, passes
// deliver none.
func (topic *Topic[Message]) Subscribe(deliver func(Message)) (leave func()) {
	return topic.subscribe(func(published *publishedMessage[Message]) {
		if message, found := published.value(); found {
			deliver(message)
		}
	})
}

// subscribe passes deliver every message published from now, as it is on
// its way, until leave is called.
func (topic *Topic[Message]) subscribe(deliver func(*publishedMessage[Message])) (leave func()) {
	topic.lock.Lock()
	target := topic.current()
	if target.family != nil {
		target.family.topics[target.key] = target
	}
	subscribed := &subscriber[Message]{deliver: deliver}
	target.subscribers[subscribed] = struct{}{}
	listen := target.claimListening()
	topic.lock.Unlock()
	listen()
	var once sync.Once
	return func() {
		once.Do(func() {
			topic.lock.Lock()
			delete(target.subscribers, subscribed)
			var unlink func()
			if len(target.subscribers) == 0 {
				unlink, target.unlink = target.unlink, nil
				if target.family != nil && target.family.topics[target.key] == target {
					delete(target.family.topics, target.key)
				}
			}
			topic.lock.Unlock()
			if unlink != nil {
				unlink()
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
