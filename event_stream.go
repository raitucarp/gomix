package gomix

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/raitucarp/gomix/i18n"
)

// EventStream is an open stream of server-sent events: the address it was
// opened at, and the messages of type Message it sends the browser, each
// as an event. Messages are JSON, but for a Message that is a component:
// those are sent as their markup, for htmx to swap into the page, in the
// stream's Language. An EventStream may be sent to from any goroutine.
//
// The browser opens a stream again whenever it ends, as EventSource does.
type EventStream[Address, Message any] struct {
	// Address is the address the stream was opened at, read from its
	// route.
	Address Address

	request    *http.Request
	writer     http.ResponseWriter
	controller *http.ResponseController
	context    context.Context
	cancel     context.CancelFunc
	outbox     chan streamedMessage[Message]
	rendering  messageRendering
	running    sync.WaitGroup

	// writing is held while an event is written, with the styles the
	// stream has sent and whether its handler has returned.
	writing  sync.Mutex
	sent     sentStyles
	finished bool

	mutex   sync.Mutex
	leaving []func()
}

// streamedMessage is a published message on its way to the browser, and
// the event it goes as.
type streamedMessage[Message any] struct {
	event     ServerEvent
	published *publishedMessage[Message]
}

// errStreamEnded is what sending to a stream that ended returns.
var errStreamEnded = errors.New("gomix: the event stream has ended")

// Send sends message as a ServerMessage event, and waits until it is
// written.
func (stream *EventStream[Address, Message]) Send(message Message) error {
	return stream.SendEvent(ServerMessage, message)
}

// SendEvent sends message as event, and waits until it is written: as
// JSON, or as its markup for a component. A component's styles go ahead
// of it, in an element htmx adds to the page's head, the first time the
// stream sends them.
func (stream *EventStream[Address, Message]) SendEvent(event ServerEvent, message Message) error {
	return stream.SendEventWithID(event, noServerEventID, message)
}

// SendWithID sends message as a ServerMessage event with id, and waits
// until it is written. A browser that loses the stream opens it again
// with the id of the last event it read, for LastEventID.
func (stream *EventStream[Address, Message]) SendWithID(id ServerEventID, message Message) error {
	return stream.SendEventWithID(ServerMessage, id, message)
}

// SendEventWithID sends message as event with id, as SendEvent does. An
// event sent without one leaves the id the browser last read as it is.
func (stream *EventStream[Address, Message]) SendEventWithID(event ServerEvent, id ServerEventID, message Message) error {
	encoded, err := stream.rendering.encode(message)
	if err != nil {
		return err
	}
	return stream.writeEvent(event, id, encoded)
}

// LastEventID is the id of the last event the browser read, which it
// sends when it opens the stream again after losing it, and whether it
// sent one: the handler sends what came after it, so nothing is missed.
//
//	func chat(stream *EventStream[RoomAddress, ChatEvent]) error {
//		if last, found := stream.LastEventID(); found {
//			for _, missed := range history.After(last) {
//				stream.SendWithID(missed.ID, missed.Event)
//			}
//		}
//		...
//	}
func (stream *EventStream[Address, Message]) LastEventID() (ServerEventID, bool) {
	id := ServerEventID(stream.request.Header.Get(string(HeaderLastEventID)))
	return id, id != noServerEventID
}

// Join sends every message published to topic as a ServerMessage event,
// until the stream ends or leave is called. A stream that falls behind,
// with messages waiting that it cannot write as fast as they come, is
// ended, and the browser opens it again.
func (stream *EventStream[Address, Message]) Join(topic *Topic[Message]) (leave func()) {
	return stream.JoinAs(ServerMessage, topic)
}

// JoinAs sends every message published to topic as event, as Join does.
func (stream *EventStream[Address, Message]) JoinAs(event ServerEvent, topic *Topic[Message]) (leave func()) {
	leave = topic.subscribe(func(published *publishedMessage[Message]) {
		stream.deliver(streamedMessage[Message]{event: event, published: published})
	})
	stream.mutex.Lock()
	stream.leaving = append(stream.leaving, leave)
	stream.mutex.Unlock()
	return leave
}

// Context ends when the stream does: when the browser leaves, the
// connection fails, or the handler returns.
func (stream *EventStream[Address, Message]) Context() context.Context {
	return stream.context
}

// Header is the value of the request header name that opened the stream.
func (stream *EventStream[Address, Message]) Header(name HeaderName) string {
	return stream.request.Header.Get(string(name))
}

// Cookie is the value of the cookie called name that the request opening
// the stream sent, and whether it sent one.
func (stream *EventStream[Address, Message]) Cookie(name string) (string, bool) {
	cookie, err := stream.request.Cookie(name)
	if err != nil {
		return "", false
	}
	return cookie.Value, true
}

// Language is the language the stream renders the components it sends in:
// the language of the page that opened it, read from the stream's path as
// a page's is, /id/events/prices in Indonesian.
func (stream *EventStream[Address, Message]) Language() i18n.Language {
	return stream.rendering.language
}

// Request is the request that opened the stream, as net/http holds it.
func (stream *EventStream[Address, Message]) Request() *http.Request {
	return stream.request
}

// writeEvent writes encoded as event with id, if it has one, led by its
// styles when the stream has not sent them yet.
func (stream *EventStream[Address, Message]) writeEvent(event ServerEvent, id ServerEventID, encoded encodedMessage) error {
	stream.writing.Lock()
	defer stream.writing.Unlock()
	data, withStyles := stream.sent.ahead(encoded)
	if err := stream.write(serverEventText(event, id, data)); err != nil {
		return err
	}
	if withStyles {
		stream.sent[encoded.stylesKey] = true
	}
	return nil
}

// write writes text and flushes it to the browser, ending the stream when
// it cannot. The writing lock is held.
func (stream *EventStream[Address, Message]) write(text []byte) error {
	if stream.finished || stream.context.Err() != nil {
		return errStreamEnded
	}
	stream.controller.SetWriteDeadline(time.Now().Add(socketWriteTimeout))
	_, err := stream.writer.Write(text)
	if err == nil {
		err = stream.controller.Flush()
	}
	if err != nil {
		stream.cancel()
	}
	return err
}

// deliver queues a published message for writing, or ends a stream whose
// queue is full.
func (stream *EventStream[Address, Message]) deliver(message streamedMessage[Message]) {
	select {
	case stream.outbox <- message:
	default:
		stream.cancel()
	}
}

// sendPublished writes the published messages as they come.
func (stream *EventStream[Address, Message]) sendPublished() {
	defer stream.running.Done()
	for {
		select {
		case <-stream.context.Done():
			return
		case streamed := <-stream.outbox:
			encoded, err := streamed.published.encode(stream.rendering)
			if err != nil {
				log.Printf("gomix: a published message cannot be sent: %v", err)
				continue
			}
			if err := stream.writeEvent(streamed.event, noServerEventID, encoded); err != nil {
				return
			}
		}
	}
}

// beat writes a heartbeat every interval.
func (stream *EventStream[Address, Message]) beat(interval time.Duration) {
	defer stream.running.Done()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-stream.context.Done():
			return
		case <-ticker.C:
			stream.writing.Lock()
			err := stream.write([]byte(heartbeatText))
			stream.writing.Unlock()
			if err != nil {
				return
			}
		}
	}
}

// finish ends the stream once its handler returns: it leaves every topic,
// stops the stream's goroutines, and lets nothing write after.
func (stream *EventStream[Address, Message]) finish() {
	stream.mutex.Lock()
	leaving := stream.leaving
	stream.leaving = nil
	stream.mutex.Unlock()
	for _, leave := range leaving {
		leave()
	}
	stream.cancel()
	stream.running.Wait()
	stream.writing.Lock()
	stream.finished = true
	stream.writing.Unlock()
}
