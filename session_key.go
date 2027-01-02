package gomix

import (
	"encoding/json"
	"fmt"
	"log"
)

// SessionKey names one value a session keeps, and types it, so what is
// put under a key and what is read back are the same type. Declare each
// once, at package level; its name is where the value is kept, and two
// keys of one app must not share one.
//
//	var basketKey = NewSessionKey[Basket]("basket")
//
//	basket, _ := basketKey.Get(page)
//	basketKey.Put(page, basket.With(item))
//
// A value is kept as JSON, so its fields must be exported to survive.
type SessionKey[Value any] struct {
	name string
}

// NewSessionKey declares the key called name for values of type Value.
func NewSessionKey[Value any](name string) SessionKey[Value] {
	if name == "" {
		panic("gomix: a session key needs a name")
	}
	return SessionKey[Value]{name: name}
}

// Name is where the key keeps its value in the session.
func (key SessionKey[Value]) Name() string {
	return key.name
}

// Get is the value the session of from's request keeps under the key,
// and whether it keeps one.
func (key SessionKey[Value]) Get(from requested) (Value, bool) {
	return key.GetIn(SessionOf(from))
}

// GetIn is the value session keeps under the key, and whether it keeps
// one. A value that no longer reads as Value, such as one kept before
// its type changed, counts as none.
func (key SessionKey[Value]) GetIn(session *Session) (Value, bool) {
	var value Value
	raw, found := session.raw(key.name)
	if !found {
		return value, false
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		log.Printf("gomix: session key %s: %v", key.name, err)
		return value, false
	}
	return value, true
}

// Put keeps value under the key in the session of from's request.
func (key SessionKey[Value]) Put(from requested, value Value) {
	key.PutIn(SessionOf(from), value)
}

// PutIn keeps value under the key in session. It panics on a value JSON
// cannot write, such as a channel, which is a mistake in the program.
func (key SessionKey[Value]) PutIn(session *Session, value Value) {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("gomix: session key %s: %v", key.name, err))
	}
	session.put(key.name, raw)
}

// Remove forgets the value under the key in the session of from's
// request.
func (key SessionKey[Value]) Remove(from requested) {
	key.RemoveIn(SessionOf(from))
}

// RemoveIn forgets the value under the key in session.
func (key SessionKey[Value]) RemoveIn(session *Session) {
	session.remove(key.name)
}

// Take is the value under the key in the session of from's request, which
// it then forgets, and whether there was one: a value read once, such as
// a flash message.
func (key SessionKey[Value]) Take(from requested) (Value, bool) {
	return key.TakeIn(SessionOf(from))
}

// TakeIn is the value under the key in session, which it then forgets,
// and whether there was one.
func (key SessionKey[Value]) TakeIn(session *Session) (Value, bool) {
	var value Value
	raw, found := session.remove(key.name)
	if !found {
		return value, false
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		log.Printf("gomix: session key %s: %v", key.name, err)
		return value, false
	}
	return value, true
}
