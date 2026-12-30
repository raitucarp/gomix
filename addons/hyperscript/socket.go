package hyperscript

import (
	"net/url"
	"time"
)

// NewSocket declares a web socket to address. It needs ExtensionSocket.
func NewSocket(address *url.URL) *Socket {
	return &Socket{name: GeneratedName("Socket"), address: address}
}

// Socket is a web socket and what it does with the messages it gets.
type Socket struct {
	name     string
	address  *url.URL
	timeout  time.Duration
	json     bool
	commands []Command
}

// Timeout gives up on a remote call after duration.
func (socket *Socket) Timeout(duration time.Duration) *Socket {
	socket.timeout = duration
	return socket
}

// OnMessage runs commands for each message, which they read as It.
func (socket *Socket) OnMessage(commands ...Command) *Socket {
	socket.commands = commands
	return socket
}

// OnJsonMessage runs commands for each message, read as JSON into It.
func (socket *Socket) OnJsonMessage(commands ...Command) *Socket {
	socket.json = true
	socket.commands = commands
	return socket
}

// HyperscriptFeature declares the socket. Put it in a Definitions script.
func (socket *Socket) HyperscriptFeature() string {
	written := "socket " + socket.name + " " + socket.address.String()
	if socket.timeout > 0 {
		written += " with timeout " + Duration(socket.timeout).source
	}
	if socket.commands != nil {
		written += " on message"
		if socket.json {
			written += " as JSON"
		}
		written += " " + body(socket.commands)
	}
	return written + " end"
}

// HyperscriptExpression reads the socket, for Send's To: an event sent to
// it goes to the server as JSON.
func (socket *Socket) HyperscriptExpression() string { return socket.name }

// RemoteCall calls method on the server, through the socket, and is what
// the server answers.
func (socket *Socket) RemoteCall(method MethodName, arguments ...Expression) Value {
	return plain(socket.name + ".rpc." + string(method) + "(" + list(arguments) + ")")
}
