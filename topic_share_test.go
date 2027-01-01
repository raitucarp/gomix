package gomix

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/raitucarp/gomix/components"
)

// countingBroker is a MemoryBroker that counts the subscriptions it
// holds, by subject.
type countingBroker struct {
	*MemoryBroker
	mutex sync.Mutex
	held  map[string]int
}

func newCountingBroker() *countingBroker {
	return &countingBroker{MemoryBroker: NewMemoryBroker(), held: map[string]int{}}
}

func (broker *countingBroker) Subscribe(subject string, deliver func([]byte)) (func(), error) {
	unsubscribe, err := broker.MemoryBroker.Subscribe(subject, deliver)
	broker.mutex.Lock()
	broker.held[subject]++
	broker.mutex.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			unsubscribe()
			broker.mutex.Lock()
			broker.held[subject]--
			broker.mutex.Unlock()
		})
	}, err
}

func (broker *countingBroker) subscriptions(subject string) int {
	broker.mutex.Lock()
	defer broker.mutex.Unlock()
	return broker.held[subject]
}

// roomServer serves a socket that joins its room of rooms, shared through
// broker, as one of an app's servers; joined tells when a socket joined.
func roomServer(t *testing.T, broker Broker, rooms *Topics[int, chatEvent], joined *sync.WaitGroup) *httptest.Server {
	t.Helper()
	return serve(t,
		ShareTopics(broker, rooms.Shared("rooms")),
		WebSocket(SocketAt(roomSocketRoute, func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
			socket.Join(rooms.Of(socket.Address.Room))
			joined.Done()
			<-socket.Context().Done()
			return nil
		})),
	)
}

func TestSharedTopicsReachEveryServer(t *testing.T) {
	broker := newCountingBroker()
	first, second := NewTopics[int, chatEvent](), NewTopics[int, chatEvent]()
	var joined sync.WaitGroup
	joined.Add(2)
	onFirst, _, err := dial(t, roomServer(t, broker, first, &joined), "/ws/rooms/7", nil)
	if err != nil {
		t.Fatal(err)
	}
	onSecond, _, err := dial(t, roomServer(t, broker, second, &joined), "/ws/rooms/7", nil)
	if err != nil {
		t.Fatal(err)
	}
	joined.Wait()
	if held := broker.subscriptions("rooms.7"); held != 2 {
		t.Errorf("%d subscriptions to rooms.7, want one for each server", held)
	}

	first.Publish(7, chatEvent{Room: 7, Text: "from the first"})
	second.Publish(7, chatEvent{Room: 7, Text: "from the second"})
	for server, connection := range map[string]*websocket.Conn{"first": onFirst, "second": onSecond} {
		for _, want := range []string{"from the first", "from the second"} {
			if event := receiveEvent(t, connection); event.Text != want {
				t.Errorf("%s server: %+v, want %q", server, event, want)
			}
		}
	}
}

func TestASharedTopicSubscribesWhileItHasSubscribers(t *testing.T) {
	broker := newCountingBroker()
	rooms, news := NewTopics[int, chatEvent](), NewTopic[chatEvent]()
	early := news.Subscribe(func(chatEvent) {})
	defer early()
	newApplication(ShareTopics(broker, rooms.Shared("rooms"), news.Shared("news")))
	if held := broker.subscriptions("news"); held != 1 {
		t.Errorf("a topic with a subscriber before it was shared: %d subscriptions", held)
	}

	leave := rooms.Of(1).Subscribe(func(chatEvent) {})
	other := rooms.Of(2).Subscribe(func(chatEvent) {})
	if broker.subscriptions("rooms.1") != 1 || broker.subscriptions("rooms.2") != 1 {
		t.Errorf("subscriptions %v", broker.held)
	}
	leave()
	if held := broker.subscriptions("rooms.1"); held != 0 {
		t.Errorf("an empty key still holds %d subscriptions", held)
	}
	other()
	if held := broker.subscriptions("rooms.2"); held != 0 {
		t.Errorf("an empty key still holds %d subscriptions", held)
	}
}

func TestSubscribersOfASharedTopicReadMessagesBack(t *testing.T) {
	broker := NewMemoryBroker()
	here, there := NewTopic[chatEvent](), NewTopic[chatEvent]()
	newApplication(ShareTopics(broker, here.Shared("news")))
	newApplication(ShareTopics(broker, there.Shared("news")))
	received := make(chan chatEvent, 2)
	defer here.Subscribe(func(event chatEvent) { received <- event })()
	defer there.Subscribe(func(event chatEvent) { received <- event })()

	here.Publish(chatEvent{Room: 1, Text: "read back"})
	for range 2 {
		select {
		case event := <-received:
			if event != (chatEvent{Room: 1, Text: "read back"}) {
				t.Errorf("event %+v", event)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("a subscriber never got the message")
		}
	}
}

func TestASharedTopicOfComponentsSendsTheirMarkup(t *testing.T) {
	broker := NewMemoryBroker()
	here, there := NewTopic[components.IsComponent](), NewTopic[components.IsComponent]()
	newApplication(ShareTopics(broker, here.Shared("notices")))
	joined := make(chan struct{})
	server := serve(t,
		ShareTopics(broker, there.Shared("notices")),
		ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, components.IsComponent]) error {
			stream.Join(there)
			close(joined)
			<-stream.Context().Done()
			return nil
		})),
	)
	plain := 0
	defer there.Subscribe(func(components.IsComponent) { plain++ })()
	reader := openStream(t, server, "/events/markets/GO")
	<-joined

	here.Publish(notice("across"))
	event := reader.next(t)
	if !strings.HasPrefix(event.data, stylesAhead) || !strings.HasSuffix(event.data, ">across") {
		t.Errorf("event %s", event.data)
	}
	if plain != 0 {
		t.Errorf("a component from another server reached %d plain subscribers", plain)
	}
}

func TestMemoryBrokerPassesPayloadsToSubscribers(t *testing.T) {
	broker := NewMemoryBroker()
	var got []string
	unsubscribe, err := broker.Subscribe("news", func(payload []byte) { got = append(got, string(payload)) })
	if err != nil {
		t.Fatal(err)
	}
	broker.Publish(context.Background(), "news", []byte("one"))
	broker.Publish(context.Background(), "weather", []byte("elsewhere"))
	unsubscribe()
	broker.Publish(context.Background(), "news", []byte("after"))
	if strings.Join(got, ",") != "one" {
		t.Errorf("got %v", got)
	}
}
