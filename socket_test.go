package gomix

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type roomAddress struct {
	Room int `route:"room"`
}

type chatMessage struct {
	Text string `json:"text"`
}

type chatEvent struct {
	Room  int    `json:"room"`
	Text  string `json:"text"`
	Error string `json:"error,omitempty"`
}

var roomSocketRoute = NewRoute[roomAddress]("/ws/rooms/{room}")

// echo answers each message with itself and the room, and a message that
// does not fit with its error.
func echo(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
	for message, err := range socket.Receive() {
		event := chatEvent{Room: socket.Address.Room, Text: message.Text}
		if err != nil {
			event.Error = err.Error()
		}
		if err := socket.Send(event); err != nil {
			return err
		}
	}
	return nil
}

// serve starts a server of the app params declare, closed when the test
// ends.
func serve(t *testing.T, params ...AppParam) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(AppHandler(params...))
	t.Cleanup(server.Close)
	return server
}

// dial opens a socket at path of server, with header.
func dial(t *testing.T, server *httptest.Server, path string, header http.Header) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	connection, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+path, &websocket.DialOptions{HTTPHeader: header})
	if err == nil {
		t.Cleanup(func() { connection.CloseNow() })
	}
	return connection, response, err
}

func sendJSON(t *testing.T, connection *websocket.Conn, message any) {
	t.Helper()
	data, _ := json.Marshal(message)
	if err := connection.Write(context.Background(), websocket.MessageText, data); err != nil {
		t.Fatal(err)
	}
}

func receiveEvent(t *testing.T, connection *websocket.Conn) chatEvent {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, data, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var event chatEvent
	if err := json.Unmarshal(data, &event); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return event
}

func TestASocketReceivesAndSendsTypedMessages(t *testing.T) {
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, echo)))
	connection, _, err := dial(t, server, "/ws/rooms/7", nil)
	if err != nil {
		t.Fatal(err)
	}
	sendJSON(t, connection, chatMessage{Text: "hello"})
	if event := receiveEvent(t, connection); event != (chatEvent{Room: 7, Text: "hello"}) {
		t.Errorf("event %+v", event)
	}
	connection.Write(context.Background(), websocket.MessageText, []byte("not json"))
	if event := receiveEvent(t, connection); !strings.Contains(event.Error, "does not fit") {
		t.Errorf("a message that does not fit: %+v", event)
	}
	sendJSON(t, connection, chatMessage{Text: "still here"})
	if event := receiveEvent(t, connection); event.Text != "still here" {
		t.Errorf("after a message that does not fit: %+v", event)
	}
}

func TestASocketAtAnAddressThatDoesNotFitIsNotFound(t *testing.T) {
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, echo)))
	if _, response, err := dial(t, server, "/ws/rooms/lobby", nil); err == nil || response == nil || response.StatusCode != http.StatusNotFound {
		t.Errorf("err %v, response %+v", err, response)
	}
}

func TestASocketTurnsDownOtherSites(t *testing.T) {
	other := http.Header{"Origin": {"https://other.test"}}
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, echo)))
	if _, response, err := dial(t, server, "/ws/rooms/1", other); err == nil || response.StatusCode != http.StatusForbidden {
		t.Errorf("another site: err %v", err)
	}
	allowed := serve(t, WebSocket(SocketAt(roomSocketRoute, echo, SocketOrigins("other.test"))))
	if _, _, err := dial(t, allowed, "/ws/rooms/1", other); err != nil {
		t.Errorf("a site allowed: %v", err)
	}
}

func TestMiddlewareGuardsASocket(t *testing.T) {
	server := serve(t, WebSocket(
		SocketAt(roomSocketRoute, echo),
		OperationGroup(UseMiddleware(refusing), SocketAt(NewRoute[roomAddress]("/ws/staff/{room}"), echo)),
	))
	if _, _, err := dial(t, server, "/ws/rooms/1", nil); err != nil {
		t.Errorf("outside the group: %v", err)
	}
	if _, response, err := dial(t, server, "/ws/staff/1", nil); err == nil || response.StatusCode != http.StatusForbidden {
		t.Errorf("without the header: %v", err)
	}
	if _, _, err := dial(t, server, "/ws/staff/1", http.Header{string(HeaderAuthorization): {"staff"}}); err != nil {
		t.Errorf("with the header: %v", err)
	}
}

func TestMembersOfATopicHearEachOther(t *testing.T) {
	rooms := NewTopics[int, chatEvent]()
	chat := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		room := rooms.Of(socket.Address.Room)
		socket.Join(room)
		socket.Send(chatEvent{Text: "joined"})
		for message, err := range socket.Receive() {
			if err != nil {
				return err
			}
			room.Publish(chatEvent{Room: socket.Address.Room, Text: message.Text})
		}
		return nil
	}
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, chat)))
	var members []*websocket.Conn
	for _, path := range []string{"/ws/rooms/1", "/ws/rooms/1", "/ws/rooms/2"} {
		connection, _, err := dial(t, server, path, nil)
		if err != nil {
			t.Fatal(err)
		}
		receiveEvent(t, connection) // joined
		members = append(members, connection)
	}
	sendJSON(t, members[0], chatMessage{Text: "hi room one"})
	for _, member := range members[:2] {
		if event := receiveEvent(t, member); event.Text != "hi room one" {
			t.Errorf("event %+v", event)
		}
	}
	sendJSON(t, members[2], chatMessage{Text: "hi room two"})
	if event := receiveEvent(t, members[2]); event.Text != "hi room two" {
		t.Errorf("room two heard %+v", event)
	}
	members[0].Close(websocket.StatusNormalClosure, "")
	members[1].Close(websocket.StatusNormalClosure, "")
	waitFor(t, func() bool { return rooms.Keys() == 1 })
}

func TestASocketClosesWithWhatItsHandlerSays(t *testing.T) {
	full := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		return socket.Close(CloseCode(4001), "The room is full.")
	}
	failing := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		return errors.New("the database is down")
	}
	server := serve(t, WebSocket(
		SocketAt(roomSocketRoute, full),
		SocketAt(NewRoute[roomAddress]("/ws/failing/{room}"), failing),
	))
	for path, want := range map[string]websocket.StatusCode{"/ws/rooms/1": 4001, "/ws/failing/1": websocket.StatusInternalError} {
		connection, _, err := dial(t, server, path, nil)
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = connection.Read(context.Background())
		var closed websocket.CloseError
		if !errors.As(err, &closed) || closed.Code != want {
			t.Errorf("%s: %v, want %d", path, err, want)
		}
		if path == "/ws/rooms/1" && closed.Reason != "The room is full." {
			t.Errorf("reason %q", closed.Reason)
		}
	}
}

func TestASocketOutlivesTheServersTimeouts(t *testing.T) {
	server := httptest.NewUnstartedServer(AppHandler(WebSocket(SocketAt(roomSocketRoute, echo))))
	server.Config.ReadTimeout = 100 * time.Millisecond
	server.Config.WriteTimeout = 100 * time.Millisecond
	server.Start()
	t.Cleanup(server.Close)
	connection, _, err := dial(t, server, "/ws/rooms/3", nil)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	sendJSON(t, connection, chatMessage{Text: "later"})
	if event := receiveEvent(t, connection); event.Text != "later" {
		t.Errorf("event %+v", event)
	}
}

func TestClosingASocketIsNotAFailure(t *testing.T) {
	received := make(chan error, 1)
	closing := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		go socket.Close(CloseCode(4001), "The room is full.")
		for _, err := range socket.Receive() {
			received <- err
			return nil
		}
		received <- nil
		return nil
	}
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, closing)))
	connection, _, err := dial(t, server, "/ws/rooms/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	go connection.Read(context.Background()) // answers the close
	select {
	case err := <-received:
		if err != nil {
			t.Errorf("the server's own close came as %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Receive never ended")
	}
}

func TestAHandlerEndsWhenTheBrowserLeaves(t *testing.T) {
	ended := make(chan struct{})
	waiting := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		<-socket.Context().Done()
		close(ended)
		return nil
	}
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, waiting)))
	connection, _, err := dial(t, server, "/ws/rooms/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	connection.Close(websocket.StatusGoingAway, "")
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never heard the browser leave")
	}
}

func TestAHandlerEndsWhenTheConnectionDrops(t *testing.T) {
	waited, received := make(chan struct{}), make(chan error, 1)
	waiting := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		<-socket.Context().Done()
		close(waited)
		return nil
	}
	receiving := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		for _, err := range socket.Receive() {
			received <- err
			return nil
		}
		received <- nil
		return nil
	}
	server := serve(t, WebSocket(
		SocketAt(roomSocketRoute, waiting),
		SocketAt(NewRoute[roomAddress]("/ws/receiving/{room}"), receiving),
	))
	for _, path := range []string{"/ws/rooms/1", "/ws/receiving/1"} {
		connection, _, err := dial(t, server, path, nil)
		if err != nil {
			t.Fatal(err)
		}
		connection.CloseNow() // no close frame, as when the network goes
	}
	select {
	case <-waited:
	case <-time.After(5 * time.Second):
		t.Fatal("a handler waiting on its context never heard the connection drop")
	}
	select {
	case err := <-received:
		if err == nil {
			t.Error("Receive ended without saying the connection failed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a receiving handler never heard the connection drop")
	}
}

// TestReceiveSaysWhyWhateverEndedTheSocket ends a socket from outside it,
// as net/http ends a request's context when its connection goes, before
// the socket reads that the connection failed.
func TestReceiveSaysWhyWhateverEndedTheSocket(t *testing.T) {
	received := make(chan error, 1)
	endingSoon := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			ending, end := context.WithCancel(request.Context())
			time.AfterFunc(100*time.Millisecond, end)
			next.ServeHTTP(writer, request.WithContext(ending))
		})
	}
	server := serve(t, WebSocket(
		UseMiddleware(endingSoon),
		SocketAt(roomSocketRoute, func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
			for _, err := range socket.Receive() {
				received <- err
				return nil
			}
			received <- nil
			return nil
		}),
	))
	if _, _, err := dial(t, server, "/ws/rooms/1", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-received:
		if err == nil {
			t.Error("Receive ended without saying why")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never heard the socket end")
	}
}

func TestASlowSocketIsClosedRatherThanHoldingUpATopic(t *testing.T) {
	topic := NewTopic[chatEvent]()
	joined := make(chan struct{})
	listening := func(socket *Socket[roomAddress, chatMessage, chatEvent]) error {
		socket.Join(topic)
		close(joined)
		<-socket.Context().Done()
		return nil
	}
	server := serve(t, WebSocket(SocketAt(roomSocketRoute, listening, SocketReadLimit(1<<20))))
	connection, _, err := dial(t, server, "/ws/rooms/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	connection.SetReadLimit(-1)
	<-joined
	large := chatEvent{Text: strings.Repeat("x", 64<<10)}
	for range 400 {
		topic.Publish(large)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for {
		if _, _, err := connection.Read(ctx); err != nil {
			if status := websocket.CloseStatus(err); status != websocket.StatusTryAgainLater {
				t.Errorf("closed with %v", err)
			}
			return
		}
	}
}

func TestTopicsLetGoOfEmptyKeys(t *testing.T) {
	rooms := NewTopics[string, string]()
	var heard []string
	first := rooms.Of("lobby")
	leave := first.Subscribe(func(message string) { heard = append(heard, "first "+message) })
	if rooms.Of("lobby") != first || rooms.Keys() != 1 {
		t.Fatal("a key with a subscriber has one topic")
	}
	rooms.Publish("lobby", "a")
	leave()
	leave()
	if rooms.Keys() != 0 {
		t.Errorf("an empty key is held")
	}
	second := rooms.Of("lobby")
	second.Subscribe(func(message string) { heard = append(heard, "second "+message) })
	first.Publish("b") // a topic let go of passes on to the key's topic now
	rooms.Publish("garden", "nobody hears this")
	if got := strings.Join(heard, ", "); got != "first a, second b" {
		t.Errorf("heard %s", got)
	}
	if first.Subscribers() != 1 || second.Subscribers() != 1 {
		t.Errorf("subscribers %d and %d", first.Subscribers(), second.Subscribers())
	}
}

// waitFor waits until condition holds, for up to five seconds.
func waitFor(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatal("the condition never held")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
