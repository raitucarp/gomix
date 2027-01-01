package hyperscript

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/raitucarp/gomix"
)

// RemoteFunctions serves functions to the pages, at the route SocketAt
// opens it at: a page's NewSocket to that route calls them by name with
// RemoteCall, and the call returns what the function returns.
//
//	WebSocket(
//		SocketAt(CounterSocketRoute, hyperscript.RemoteFunctions(
//			hyperscript.NewRemoteFunction(Increment, increment),
//		)),
//	)
//
// A socket's calls run one at a time, in the order they come. A message
// that is not a call, such as an event sent to the socket, is left alone.
func RemoteFunctions[Address any](functions ...RemoteFunction[Address]) func(socket *gomix.Socket[Address, RemoteCall, RemoteReply]) error {
	byName := map[MethodName]RemoteFunction[Address]{}
	for _, function := range functions {
		byName[function.name] = function
	}
	return func(socket *gomix.Socket[Address, RemoteCall, RemoteReply]) error {
		for call, err := range socket.Receive() {
			if err != nil {
				if socket.Context().Err() != nil {
					return err
				}
				continue // A message that is not JSON is no call.
			}
			if call.Identifier == "" {
				continue
			}
			if err := socket.Send(answer(socket, byName, call)); err != nil {
				return err
			}
		}
		return nil
	}
}

// answer runs the function call names, and is its reply.
func answer[Address any](socket *gomix.Socket[Address, RemoteCall, RemoteReply], byName map[MethodName]RemoteFunction[Address], call RemoteCall) RemoteReply {
	reply := RemoteReply{Identifier: call.Identifier}
	function, found := byName[call.Function]
	if !found {
		reply.Throw = fmt.Sprintf(noSuchFunction, call.Function)
		return reply
	}
	returned, err := function.call(socket, call.Arguments)
	var remote *RemoteError
	switch {
	case errors.As(err, &remote):
		reply.Throw = cmp.Or(remote.Message, serverFailed)
	case err != nil:
		log.Printf("gomix: remote function %s: %v", call.Function, err)
		reply.Throw = serverFailed
	default:
		if _, err := json.Marshal(returned); err != nil {
			log.Printf("gomix: remote function %s returned what JSON cannot hold: %v", call.Function, err)
			reply.Throw = serverFailed
			return reply
		}
		reply.Return = returned
	}
	return reply
}
