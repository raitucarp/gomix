package hyperscript_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/hyperscript"
)

type counterAddress struct {
	Counter string `route:"counter"`
}

var counterSocketRoute = gomix.NewRoute[counterAddress]("/ws/counters/{counter}")

const (
	add      hyperscript.MethodName = "add"
	name     hyperscript.MethodName = "name"
	withdraw hyperscript.MethodName = "withdraw"
	crash    hyperscript.MethodName = "crash"
)

type addArguments struct {
	First  int
	Second int
}

// serveFunctions serves the test's functions and opens a socket to them.
func serveFunctions(t *testing.T) *websocket.Conn {
	t.Helper()
	server := httptest.NewServer(gomix.AppHandler(gomix.WebSocket(
		gomix.SocketAt(counterSocketRoute, hyperscript.RemoteFunctions(
			hyperscript.NewRemoteFunction(add, func(request *hyperscript.RemoteRequest[counterAddress, addArguments]) (int, error) {
				return request.Arguments.First + request.Arguments.Second, nil
			}),
			hyperscript.NewRemoteFunction(name, func(request *hyperscript.RemoteRequest[counterAddress, struct{}]) (string, error) {
				return request.Address.Counter, nil
			}),
			hyperscript.NewRemoteFunction(withdraw, func(request *hyperscript.RemoteRequest[counterAddress, struct{}]) (int, error) {
				return 0, &hyperscript.RemoteError{Message: "The account is empty."}
			}),
			hyperscript.NewRemoteFunction(crash, func(request *hyperscript.RemoteRequest[counterAddress, struct{}]) (int, error) {
				return 0, errors.New("the database is down")
			}),
		)),
	)))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	connection, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/ws/counters/visits", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.CloseNow() })
	return connection
}

// call sends message as a page's socket does, and reads the reply.
func call(t *testing.T, connection *websocket.Conn, message string) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := connection.Write(ctx, websocket.MessageText, []byte(message)); err != nil {
		t.Fatal(err)
	}
	_, data, err := connection.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var reply map[string]any
	if err := json.Unmarshal(data, &reply); err != nil {
		t.Fatalf("%s: %v", data, err)
	}
	return reply
}

func TestRemoteFunctionsAnswerCalls(t *testing.T) {
	connection := serveFunctions(t)
	cases := []struct {
		name    string
		message string
		want    map[string]any
	}{
		{"arguments in order", `{"iid":"1","function":"add","args":[2,3]}`, map[string]any{"iid": "1", "return": 5.0}},
		{"arguments left out", `{"iid":"2","function":"add","args":[2]}`, map[string]any{"iid": "2", "return": 2.0}},
		{"the address", `{"iid":"3","function":"name","args":[]}`, map[string]any{"iid": "3", "return": "visits"}},
		{"a remote error", `{"iid":"4","function":"withdraw","args":[]}`, map[string]any{"iid": "4", "return": nil, "throw": "The account is empty."}},
		{"another error", `{"iid":"5","function":"crash","args":[]}`, map[string]any{"iid": "5", "return": nil, "throw": "The server failed."}},
		{"no such function", `{"iid":"6","function":"divide","args":[]}`, map[string]any{"iid": "6", "return": nil, "throw": "The server has no function called divide."}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			reply := call(t, connection, test.message)
			if len(reply) != len(test.want) {
				t.Errorf("reply %v, want %v", reply, test.want)
			}
			for key, want := range test.want {
				if reply[key] != want {
					t.Errorf("%s = %v, want %v", key, reply[key], want)
				}
			}
		})
	}
}

func TestRemoteFunctionsThrowForArgumentsThatDoNotFit(t *testing.T) {
	connection := serveFunctions(t)
	for _, message := range []string{
		`{"iid":"1","function":"add","args":["two",3]}`,
		`{"iid":"2","function":"add","args":[1,2,3]}`,
	} {
		reply := call(t, connection, message)
		if throw, _ := reply["throw"].(string); !strings.HasPrefix(throw, "The arguments of add do not fit") {
			t.Errorf("%s: reply %v", message, reply)
		}
	}
}

func TestRemoteFunctionsLeaveOtherMessagesAlone(t *testing.T) {
	connection := serveFunctions(t)
	for _, message := range []string{`{"type":"greet","name":"Ada"}`, `not json`} {
		connection.Write(context.Background(), websocket.MessageText, []byte(message))
	}
	if reply := call(t, connection, `{"iid":"1","function":"add","args":[1,1]}`); reply["iid"] != "1" || reply["return"] != 2.0 {
		t.Errorf("after other messages: %v", reply)
	}
}

func TestRemoteFunctionArgumentsAreAStruct(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("arguments that are not a struct were taken")
		}
	}()
	hyperscript.NewRemoteFunction(add, func(request *hyperscript.RemoteRequest[counterAddress, int]) (int, error) {
		return request.Arguments, nil
	})
}
