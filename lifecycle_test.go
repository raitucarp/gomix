package gomix

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func TestHealthAndReadinessAnswer(t *testing.T) {
	failing := false
	app := newApplication(
		HealthAt("/health"),
		ReadinessAt("/ready", NewReadinessCheck("database", func(ctx context.Context) error {
			if failing {
				return errors.New("no answer")
			}
			return nil
		})),
	)
	handler := app.handler()
	check := func(path string) (int, string) {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		return recorder.Code, recorder.Body.String()
	}
	if status, body := check("/health"); status != http.StatusOK || body != `{"status":"alive"}` {
		t.Errorf("health: %d %s", status, body)
	}
	if status, body := check("/ready"); status != http.StatusOK || body != `{"status":"ready","checks":{"database":"ok"}}` {
		t.Errorf("ready: %d %s", status, body)
	}
	failing = true
	if status, body := check("/ready"); status != http.StatusServiceUnavailable || !strings.Contains(body, `"database":"no answer"`) {
		t.Errorf("not ready: %d %s", status, body)
	}
	app.lifecycle.draining.Store(true)
	failing = false
	if status, body := check("/ready"); status != http.StatusServiceUnavailable || !strings.Contains(body, "stopping") {
		t.Errorf("stopping: %d %s", status, body)
	}
}

// running is an app served on a port of its own until stop is called.
type running struct {
	address string
	stop    context.CancelFunc
	done    chan error
}

func start(t *testing.T, params ...AppParam) *running {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	app := newApplication(params...)
	served := &running{address: "http://" + listener.Addr().String(), stop: stop, done: make(chan error, 1)}
	go func() { served.done <- app.serveOn(ctx, listener) }()
	t.Cleanup(stop)
	return served
}

func (served *running) stopped(t *testing.T) error {
	t.Helper()
	served.stop()
	select {
	case err := <-served.done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the app did not stop")
		return nil
	}
}

type tick struct {
	Count int `json:"count"`
}

// waitingStream joins nothing and waits for the stream to end.
func waitingStream(stream *EventStream[struct{}, tick]) error {
	stream.Send(tick{Count: 1})
	<-stream.Context().Done()
	return nil
}

func TestAStoppingServerClosesSocketsEndsStreamsAndFinishesRequests(t *testing.T) {
	var order []string
	var orderMutex sync.Mutex
	note := func(what string) LifecycleHook {
		return func(ctx context.Context) error {
			orderMutex.Lock()
			defer orderMutex.Unlock()
			order = append(order, what)
			return nil
		}
	}
	slowStarted := make(chan struct{})
	served := start(t,
		OnServerStart(note("start")),
		OnServerShutdown(note("first added")),
		OnServerShutdown(note("last added")),
		WebSocket(SocketAt(roomSocketRoute, echo)),
		ServerSentEvents(EventStreamAt(NewRoute[struct{}]("/events"), waitingStream)),
		Web(PageAt("/slow", PageComponent(func(page *Page) components.IsComponent {
			close(slowStarted)
			time.Sleep(300 * time.Millisecond)
			return element.Text("finished")
		}))),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	socket, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(served.address, "http")+"/ws/rooms/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()
	stream, err := http.Get(served.address + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	lines := bufio.NewReader(stream.Body)
	if first, _ := lines.ReadString('\n'); !strings.HasPrefix(first, "data:") {
		t.Fatalf("the stream began with %q", first)
	}
	slowBody := make(chan string, 1)
	go func() {
		response, err := http.Get(served.address + "/slow")
		if err != nil {
			slowBody <- err.Error()
			return
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		slowBody <- string(body)
	}()
	socketClosed := make(chan error, 1)
	go func() {
		_, _, err := socket.Read(ctx)
		socketClosed <- err
	}()
	<-slowStarted
	if err := served.stopped(t); err != nil {
		t.Fatalf("the app stopped with %v", err)
	}
	if err := <-socketClosed; websocket.CloseStatus(err) != websocket.StatusServiceRestart {
		t.Errorf("the socket closed with %v, want the service restarting", err)
	}
	if _, err := io.ReadAll(lines); err != nil {
		t.Errorf("the stream did not end cleanly: %v", err)
	}
	if body := <-slowBody; !strings.Contains(body, "finished") {
		t.Errorf("the request under way got %q", body)
	}
	if strings.Join(order, ",") != "start,last added,first added" {
		t.Errorf("hooks ran as %v", order)
	}
	if _, err := http.Get(served.address + "/slow"); err == nil {
		t.Error("the stopped server took a request")
	}
}

func TestAStreamThatWillNotEndRunsOutTheShutdownsTime(t *testing.T) {
	stuck := make(chan struct{})
	defer close(stuck)
	served := start(t,
		ShutdownTimeout(200*time.Millisecond),
		ServerSentEvents(EventStreamAt(NewRoute[struct{}]("/stuck"), func(stream *EventStream[struct{}, tick]) error {
			<-stuck
			return nil
		})),
	)
	stream, err := http.Get(served.address + "/stuck")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	started := time.Now()
	if err := served.stopped(t); err == nil {
		t.Error("a stream that would not end stopped cleanly")
	}
	if took := time.Since(started); took > 3*time.Second {
		t.Errorf("stopping took %s, past its timeout", took)
	}
}

func TestAFailedStartHookStopsTheApp(t *testing.T) {
	stopped := false
	served := start(t,
		OnServerStart(func(ctx context.Context) error { return errors.New("no database") }),
		OnServerShutdown(func(ctx context.Context) error { stopped = true; return nil }),
	)
	select {
	case err := <-served.done:
		if err == nil || !strings.Contains(err.Error(), "no database") {
			t.Errorf("the app started with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the app did not stop")
	}
	if !stopped {
		t.Error("the shutdown hooks did not run")
	}
}

func TestNoSocketOpensOnceStopping(t *testing.T) {
	life := newLifecycle()
	leave, entered := life.enter()
	if !entered {
		t.Fatal("a socket could not open")
	}
	life.closeLive()
	if _, entered := life.enter(); entered {
		t.Error("a socket opened while stopping")
	}
	waited := make(chan error, 1)
	go func() { waited <- life.waitLive(context.Background()) }()
	leave()
	leave()
	if err := <-waited; err != nil || life.liveCount() != 0 {
		t.Errorf("waiting ended with %v, %d open", err, life.liveCount())
	}
}
