package hyperscript

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"

	"github.com/raitucarp/gomix"
)

// RemoteFunction is a function pages call through a socket, by its name:
// NewSocket's RemoteCall. NewRemoteFunction makes one, and RemoteFunctions
// serves them.
type RemoteFunction[Address any] struct {
	name MethodName
	call func(socket *gomix.Socket[Address, RemoteCall, RemoteReply], arguments []json.RawMessage) (any, error)
}

// RemoteRequest is a call to a remote function: the address of the socket
// it came through, and its arguments.
type RemoteRequest[Address, Arguments any] struct {
	// Address is the address the socket was opened at.
	Address Address
	// Arguments are the call's arguments.
	Arguments Arguments

	socket *gomix.Socket[Address, RemoteCall, RemoteReply]
}

// Context ends when the socket does.
func (request *RemoteRequest[Address, Arguments]) Context() context.Context {
	return request.socket.Context()
}

// Header is the value of the request header name that opened the socket.
func (request *RemoteRequest[Address, Arguments]) Header(name gomix.HeaderName) string {
	return request.socket.Header(name)
}

// Cookie is the value of the cookie called name that the request opening
// the socket sent, and whether it sent one.
func (request *RemoteRequest[Address, Arguments]) Cookie(name string) (string, bool) {
	return request.socket.Cookie(name)
}

// Request is the request that opened the socket, as net/http holds it.
func (request *RemoteRequest[Address, Arguments]) Request() *http.Request {
	return request.socket.Request()
}

// NewRemoteFunction makes function a remote function called name, the
// name the page calls it by: declare name once, as a MethodName, for both.
// Arguments is a struct whose fields take the call's arguments in order;
// arguments left out leave their fields empty, and struct{} takes none.
// What function returns goes back to the page as JSON.
//
//	const Increment MethodName = "increment"
//
//	type IncrementArguments struct {
//		By int
//	}
//
//	func increment(request *RemoteRequest[CounterAddress, IncrementArguments]) (int, error) {
//		return counter.Add(request.Arguments.By), nil
//	}
//
// It panics when Arguments is not a struct.
func NewRemoteFunction[Address, Arguments, Result any](name MethodName, function func(request *RemoteRequest[Address, Arguments]) (Result, error)) RemoteFunction[Address] {
	if kind := reflect.TypeFor[Arguments]().Kind(); kind != reflect.Struct {
		panic(fmt.Sprintf("gomix: the arguments of remote function %s are a %v, not a struct", name, kind))
	}
	return RemoteFunction[Address]{
		name: name,
		call: func(socket *gomix.Socket[Address, RemoteCall, RemoteReply], arguments []json.RawMessage) (any, error) {
			request := &RemoteRequest[Address, Arguments]{Address: socket.Address, socket: socket}
			if err := readArguments(arguments, &request.Arguments); err != nil {
				return nil, &RemoteError{Message: fmt.Sprintf(argumentsMismatch, name, err)}
			}
			return function(request)
		},
	}
}

// readArguments reads each argument into the field of into in its place.
func readArguments(arguments []json.RawMessage, into any) error {
	fields := reflect.ValueOf(into).Elem()
	var exported []reflect.Value
	for index := range fields.NumField() {
		if fields.Type().Field(index).IsExported() {
			exported = append(exported, fields.Field(index))
		}
	}
	if len(arguments) > len(exported) {
		return fmt.Errorf("%d given, at most %d taken", len(arguments), len(exported))
	}
	for index, argument := range arguments {
		if err := json.Unmarshal(argument, exported[index].Addr().Interface()); err != nil {
			return fmt.Errorf("argument %d: %w", index+1, err)
		}
	}
	return nil
}
