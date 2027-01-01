package gomix

import "context"

// Broker carries the messages of shared topics between an app's servers,
// through a service such as Redis or NATS: each server hands the broker
// what is published on it, and the broker passes every message to every
// server subscribed to its subject, the one that published it too.
// ShareTopics shares topics through one; MemoryBroker is one in the
// memory of a single process, for tests.
type Broker interface {
	// Publish hands payload to the servers subscribed to subject.
	Publish(ctx context.Context, subject string, payload []byte) error
	// Subscribe passes deliver every payload published to subject from
	// now, until unsubscribe is called. deliver must not wait, and
	// Subscribe must return before it first calls deliver.
	Subscribe(subject string, deliver func(payload []byte)) (unsubscribe func(), err error)
}
