package gomix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/raitucarp/gomix/i18n"
)

// Socket is an open web socket: the address it was opened at, the messages
// of type In the browser sends, and the messages of type Out it is sent.
// Messages are JSON, but for an Out that is a component: those are sent
// as their markup, for htmx to swap into the page, in the socket's
// Language. A Socket may be sent to from any goroutine.
type Socket[Address, In, Out any] struct {
	// Address is the address the socket was opened at, read from its route.
	Address Address

	request    *http.Request
	connection *websocket.Conn
	context    context.Context
	cancel     context.CancelFunc
	received   chan receivedMessage[In]
	outbox     chan *publishedMessage[Out]
	rendering  messageRendering
	// failure is why the connection failed, if it did, set before read
	// ends and readDone is closed.
	failure  error
	readDone chan struct{}

	mutex   sync.Mutex
	leaving []func()
	// writing is held while a message is written, with the styles the
	// socket has sent, by their key, so each goes to the page once.
	writing sync.Mutex
	sent    sentStyles
	closing sync.Once
	// closed is set when the server closes the socket, so its own close
	// is not taken for the connection failing.
	closed atomic.Bool
}

// receivedMessage is a message read from the browser, or why it could not
// be read.
type receivedMessage[In any] struct {
	message In
	err     error
}

// Receive is the messages the browser sends, in order, until it closes the
// socket or the socket ends. A message that does not fit In comes with an
// error and the socket goes on; a connection that fails ends with one.
//
//	for message, err := range socket.Receive() {
//		if err != nil {
//			return err
//		}
//		...
//	}
func (socket *Socket[Address, In, Out]) Receive() iter.Seq2[In, error] {
	return func(yield func(In, error) bool) {
		for {
			select {
			case <-socket.context.Done():
				<-socket.readDone
				if socket.failure != nil {
					var nothing In
					yield(nothing, socket.failure)
				}
				return
			case received := <-socket.received:
				if !yield(received.message, received.err) {
					return
				}
			}
		}
	}
}

// Send sends message to the browser and waits until it is sent: as JSON,
// or as its markup for a component. A component's styles go ahead of it,
// in an element htmx adds to the page's head, the first time the socket
// sends them.
func (socket *Socket[Address, In, Out]) Send(message Out) error {
	encoded, err := socket.rendering.encode(message)
	if err != nil {
		return err
	}
	return socket.writeEncoded(encoded)
}

// writeEncoded writes encoded, led by its styles when the socket has not sent
// them yet.
func (socket *Socket[Address, In, Out]) writeEncoded(encoded encodedMessage) error {
	socket.writing.Lock()
	defer socket.writing.Unlock()
	data, withStyles := socket.sent.ahead(encoded)
	timeout, cancel := context.WithTimeout(socket.context, socketWriteTimeout)
	defer cancel()
	if err := socket.connection.Write(timeout, websocket.MessageText, data); err != nil {
		return err
	}
	if withStyles {
		socket.sent[encoded.stylesKey] = true
	}
	return nil
}

// Join sends the socket every message published to topic, until the socket
// ends or leave is called. A socket that falls behind, with messages
// waiting that it cannot send as fast as they come, is closed with
// CloseTryAgainLater, so one slow browser never holds up the others.
func (socket *Socket[Address, In, Out]) Join(topic *Topic[Out]) (leave func()) {
	leave = topic.subscribe(socket.deliver)
	socket.mutex.Lock()
	socket.leaving = append(socket.leaving, leave)
	socket.mutex.Unlock()
	return leave
}

// Close closes the socket with code and a reason the browser reads, such as
// CloseTryAgainLater and "The room is full.". The handler returns after.
func (socket *Socket[Address, In, Out]) Close(code CloseCode, reason string) error {
	err := errors.New("gomix: the socket is closed")
	socket.closing.Do(func() {
		socket.closed.Store(true)
		err = socket.connection.Close(websocket.StatusCode(code), reason)
		socket.cancel()
	})
	return err
}

// Context ends when the socket does: when the browser closes it, the
// connection fails, or the handler returns.
func (socket *Socket[Address, In, Out]) Context() context.Context {
	return socket.context
}

// Header is the value of the request header name that opened the socket.
func (socket *Socket[Address, In, Out]) Header(name HeaderName) string {
	return socket.request.Header.Get(string(name))
}

// Cookie is the value of the cookie called name that the request opening
// the socket sent, and whether it sent one.
func (socket *Socket[Address, In, Out]) Cookie(name string) (string, bool) {
	cookie, err := socket.request.Cookie(name)
	if err != nil {
		return "", false
	}
	return cookie.Value, true
}

// Language is the language the socket renders the components it sends in:
// the language of the page that opened it, read from the socket's path as
// a page's is, /id/ws/rooms/1 in Indonesian.
func (socket *Socket[Address, In, Out]) Language() i18n.Language {
	return socket.rendering.language
}

// Request is the request that opened the socket, as net/http holds it.
func (socket *Socket[Address, In, Out]) Request() *http.Request {
	return socket.request
}

// read reads the browser's messages for Receive until the connection
// ends, and then ends the socket's context, keeping why it failed for
// Receive, if it did: anything but the browser closing it cleanly or the
// server closing it, whichever ended the context first. It reads whether
// or not the handler receives, since pings are answered as messages are
// read.
func (socket *Socket[Address, In, Out]) read() {
	defer close(socket.readDone)
	defer socket.cancel()
	for {
		_, data, err := socket.connection.Read(socket.context)
		if err != nil {
			if !closedCleanly(err) && !socket.closed.Load() {
				socket.failure = err
			}
			return
		}
		var received receivedMessage[In]
		if err := json.Unmarshal(data, &received.message); err != nil {
			received.err = fmt.Errorf("gomix: a message that does not fit: %w", err)
		}
		if !socket.hand(received) {
			return
		}
	}
}

// hand passes received to Receive, and tells whether the socket goes on.
func (socket *Socket[Address, In, Out]) hand(received receivedMessage[In]) bool {
	select {
	case socket.received <- received:
		return true
	case <-socket.context.Done():
		return false
	}
}

// closedCleanly tells whether err is the browser closing the socket as it
// meant to: normally, or going away from the page.
func closedCleanly(err error) bool {
	status := websocket.CloseStatus(err)
	return status == websocket.StatusNormalClosure || status == websocket.StatusGoingAway
}

// deliver queues a published message for write, or closes a socket whose
// queue is full.
func (socket *Socket[Address, In, Out]) deliver(message *publishedMessage[Out]) {
	select {
	case socket.outbox <- message:
	default:
		go socket.Close(CloseTryAgainLater, "The connection is too slow to keep up.")
	}
}

// write sends the published messages as they come.
func (socket *Socket[Address, In, Out]) write() {
	for {
		select {
		case <-socket.context.Done():
			return
		case published := <-socket.outbox:
			encoded, err := published.encode(socket.rendering)
			if err != nil {
				log.Printf("gomix: a published message cannot be sent: %v", err)
				continue
			}
			if err := socket.writeEncoded(encoded); err != nil {
				socket.cancel()
				return
			}
		}
	}
}

// ping pings the browser every interval, and ends the socket when an
// answer does not come in that time.
func (socket *Socket[Address, In, Out]) ping(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-socket.context.Done():
			return
		case <-ticker.C:
			timeout, cancel := context.WithTimeout(socket.context, interval)
			err := socket.connection.Ping(timeout)
			cancel()
			if err != nil {
				socket.cancel()
				return
			}
		}
	}
}

// leaveAll leaves every topic the socket joined.
func (socket *Socket[Address, In, Out]) leaveAll() {
	socket.mutex.Lock()
	leaving := socket.leaving
	socket.leaving = nil
	socket.mutex.Unlock()
	for _, leave := range leaving {
		leave()
	}
}
