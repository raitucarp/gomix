package gomix

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/raitucarp/gomix/components"
)

type marketAddress struct {
	Market string `route:"market"`
}

type price struct {
	Symbol string `json:"symbol"`
	Cents  int    `json:"cents"`
}

var marketStreamRoute = NewRoute[marketAddress]("/events/markets/{market}")

const priceChanged ServerEvent = "price"

// serverEvent is an event as the browser reads it.
type serverEvent struct {
	name string
	data string
}

// eventReader reads the events of a stream it opened.
type eventReader struct {
	response *http.Response
	lines    *bufio.Scanner
	comments int
	retry    string
}

// openStream opens the stream at path of server, ended when the test ends.
func openStream(t *testing.T, server *httptest.Server, path string) *eventReader {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+path, nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	return &eventReader{response: response, lines: bufio.NewScanner(response.Body)}
}

// next reads the next event, with ServerMessage's name when it names none.
func (reader *eventReader) next(t *testing.T) serverEvent {
	t.Helper()
	read := make(chan serverEvent, 1)
	go func() {
		event := serverEvent{name: string(ServerMessage)}
		var data []string
		for reader.lines.Scan() {
			line := reader.lines.Text()
			switch {
			case line == "" && data != nil:
				event.data = strings.Join(data, "\n")
				read <- event
				return
			case line == "":
			case strings.HasPrefix(line, ":"):
				reader.comments++
			case strings.HasPrefix(line, "retry: "):
				reader.retry = strings.TrimPrefix(line, "retry: ")
			case strings.HasPrefix(line, "event: "):
				event.name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				data = append(data, strings.TrimPrefix(line, "data: "))
			}
		}
		close(read)
	}()
	select {
	case event, open := <-read:
		if !open {
			t.Fatal("the stream ended")
		}
		return event
	case <-time.After(5 * time.Second):
		t.Fatal("no event came")
	}
	return serverEvent{}
}

func TestAStreamSendsTypedEvents(t *testing.T) {
	server := serve(t, ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, price]) error {
		stream.Send(price{Symbol: stream.Address.Market, Cents: 100})
		stream.SendEvent(priceChanged, price{Symbol: "GO", Cents: 101})
		<-stream.Context().Done()
		return nil
	})))
	reader := openStream(t, server, "/events/markets/GO")
	if kind := reader.response.Header.Get(string(HeaderContentType)); kind != string(MediaTypeEventStream) {
		t.Errorf("content type %q", kind)
	}
	if event := reader.next(t); event != (serverEvent{"message", `{"symbol":"GO","cents":100}`}) {
		t.Errorf("first event %+v", event)
	}
	if event := reader.next(t); event != (serverEvent{"price", `{"symbol":"GO","cents":101}`}) {
		t.Errorf("named event %+v", event)
	}
}

func TestAStreamSendsComponentsWithTheirStylesOnce(t *testing.T) {
	server := serve(t, ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, components.IsComponent]) error {
		stream.Send(notice("first"))
		stream.Send(notice("second"))
		<-stream.Context().Done()
		return nil
	})))
	reader := openStream(t, server, "/events/markets/GO")
	first, second := reader.next(t), reader.next(t)
	if !strings.HasPrefix(first.data, stylesAhead) || !strings.HasSuffix(first.data, ">first") {
		t.Errorf("first %s", first.data)
	}
	if strings.Contains(second.data, "<style>") || !strings.HasPrefix(second.data, "<p id=notice") {
		t.Errorf("second %s", second.data)
	}
}

func TestAStreamCarriesTopics(t *testing.T) {
	prices, alerts := NewTopic[price](), NewTopic[price]()
	var joined sync.WaitGroup
	joined.Add(2)
	server := serve(t, ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, price]) error {
		stream.Join(prices)
		stream.JoinAs(priceChanged, alerts)
		joined.Done()
		<-stream.Context().Done()
		return nil
	})))
	readers := []*eventReader{openStream(t, server, "/events/markets/GO"), openStream(t, server, "/events/markets/GO")}
	joined.Wait()
	prices.Publish(price{Symbol: "GO", Cents: 5})
	alerts.Publish(price{Symbol: "GO", Cents: 6})
	for index, reader := range readers {
		if event := reader.next(t); event.name != "message" || !strings.Contains(event.data, `"cents":5`) {
			t.Errorf("stream %d: %+v", index, event)
		}
		if event := reader.next(t); event.name != "price" || !strings.Contains(event.data, `"cents":6`) {
			t.Errorf("stream %d: %+v", index, event)
		}
	}
	if prices.Subscribers() != 2 {
		t.Errorf("%d subscribers", prices.Subscribers())
	}
}

func TestAStreamOutlivesTheServersTimeouts(t *testing.T) {
	server := httptest.NewUnstartedServer(AppHandler(ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, price]) error {
		for cents := range 4 {
			select {
			case <-time.After(150 * time.Millisecond):
			case <-stream.Context().Done():
				return nil
			}
			stream.Send(price{Cents: cents})
		}
		<-stream.Context().Done()
		return nil
	}))))
	server.Config.ReadTimeout = 100 * time.Millisecond
	server.Config.WriteTimeout = 100 * time.Millisecond
	server.Start()
	t.Cleanup(server.Close)
	reader := openStream(t, server, "/events/markets/GO")
	for cents := range 4 {
		if event := reader.next(t); !strings.Contains(event.data, `"cents":`+string(rune('0'+cents))) {
			t.Errorf("event %d: %+v", cents, event)
		}
	}
}

func TestAStreamEndsWhenTheBrowserLeaves(t *testing.T) {
	opened, ended := make(chan struct{}), make(chan struct{})
	server := serve(t, ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, price]) error {
		close(opened)
		<-stream.Context().Done()
		close(ended)
		return nil
	})))
	ctx, cancel := context.WithCancel(context.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/events/markets/GO", nil)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	<-opened
	cancel()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the handler never heard the browser leave")
	}
}

func TestAStreamIsGuardedAndAddressed(t *testing.T) {
	waiting := func(stream *EventStream[marketAddress, price]) error {
		<-stream.Context().Done()
		return nil
	}
	server := serve(t, ServerSentEvents(
		EventStreamAt(NewRoute[roomAddress]("/events/rooms/{room}"), func(stream *EventStream[roomAddress, price]) error { return nil }),
		OperationGroup(UseMiddleware(refusing), EventStreamAt(NewRoute[marketAddress]("/events/staff/{market}"), waiting)),
	))
	for path, want := range map[string]int{"/events/rooms/lobby": http.StatusNotFound, "/events/staff/GO": http.StatusForbidden} {
		response, err := http.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != want {
			t.Errorf("%s: status %d, want %d", path, response.StatusCode, want)
		}
	}
}

func TestAStreamTellsTheBrowserWhenToReconnectAndBeats(t *testing.T) {
	server := serve(t, ServerSentEvents(EventStreamAt(marketStreamRoute, func(stream *EventStream[marketAddress, price]) error {
		time.Sleep(120 * time.Millisecond)
		stream.Send(price{Cents: 1})
		<-stream.Context().Done()
		return nil
	}, EventStreamReconnectAfter(2*time.Second), EventStreamHeartbeatEvery(50*time.Millisecond))))
	reader := openStream(t, server, "/events/markets/GO")
	reader.next(t)
	if reader.retry != "2000" {
		t.Errorf("retry %q", reader.retry)
	}
	if reader.comments == 0 {
		t.Error("no heartbeat came before the event")
	}
}

func TestServerEventText(t *testing.T) {
	cases := []struct {
		event ServerEvent
		data  string
		want  string
	}{
		{ServerMessage, `{"a":1}`, "data: {\"a\":1}\n\n"},
		{priceChanged, "one\r\ntwo\nthree", "event: price\ndata: one\ndata: two\ndata: three\n\n"},
		{"split\nname", "", "event: splitname\ndata: \n\n"},
	}
	for _, test := range cases {
		if got := string(serverEventText(test.event, []byte(test.data))); got != test.want {
			t.Errorf("%q, %q: %q, want %q", test.event, test.data, got, test.want)
		}
	}
}
