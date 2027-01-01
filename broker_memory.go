package gomix

import (
	"context"
	"sync"
)

// MemoryBroker is a Broker in the memory of one process: it passes each
// payload to every subscriber of its subject as it is published. It lets
// a test run two apps that share topics, as two servers would.
type MemoryBroker struct {
	mutex       sync.Mutex
	subscribers map[string]map[*memorySubscriber]struct{}
}

// memorySubscriber is what a MemoryBroker passes a subject's payloads to.
type memorySubscriber struct {
	deliver func(payload []byte)
}

// NewMemoryBroker makes a broker with no subscribers.
func NewMemoryBroker() *MemoryBroker {
	return &MemoryBroker{subscribers: map[string]map[*memorySubscriber]struct{}{}}
}

// Publish passes payload to every subscriber of subject now.
func (broker *MemoryBroker) Publish(ctx context.Context, subject string, payload []byte) error {
	broker.mutex.Lock()
	subscribers := make([]*memorySubscriber, 0, len(broker.subscribers[subject]))
	for subscriber := range broker.subscribers[subject] {
		subscribers = append(subscribers, subscriber)
	}
	broker.mutex.Unlock()
	for _, subscriber := range subscribers {
		subscriber.deliver(payload)
	}
	return ctx.Err()
}

// Subscribe passes deliver every payload published to subject from now,
// until unsubscribe is called.
func (broker *MemoryBroker) Subscribe(subject string, deliver func(payload []byte)) (func(), error) {
	subscriber := &memorySubscriber{deliver: deliver}
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	if broker.subscribers[subject] == nil {
		broker.subscribers[subject] = map[*memorySubscriber]struct{}{}
	}
	broker.subscribers[subject][subscriber] = struct{}{}
	var once sync.Once
	return func() {
		once.Do(func() {
			broker.mutex.Lock()
			defer broker.mutex.Unlock()
			delete(broker.subscribers[subject], subscriber)
			if len(broker.subscribers[subject]) == 0 {
				delete(broker.subscribers, subject)
			}
		})
	}, nil
}
