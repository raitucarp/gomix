package hyperscript

import (
	"net/url"
	"strings"

	"github.com/raitucarp/gomix"
)

// ServerEvent is the name of an event a server sends: gomix's own, so one
// constant names it for the EventStream that sends it and the page that
// listens.
type ServerEvent = gomix.ServerEvent

// ServerMessage is the event a server sends when it names none.
const ServerMessage = gomix.ServerMessage

// NewEventSource declares a stream of server-sent events from address. It
// needs ExtensionEventSource.
func NewEventSource(address *url.URL) *EventSource {
	return &EventSource{name: GeneratedName("EventSource"), address: address}
}

// EventSource is a stream of events from a server, and what the page
// does with each.
type EventSource struct {
	name        string
	address     *url.URL
	credentials bool
	handlers    []string
}

// WithCredentials sends cookies with the request.
func (source *EventSource) WithCredentials() *EventSource {
	source.credentials = true
	return source
}

// On runs commands for each event of this name, with its data as It.
func (source *EventSource) On(event ServerEvent, commands ...Command) *EventSource {
	return source.handle(event, "", commands)
}

// OnJson runs commands for each event of this name, with its data read as
// JSON into It.
func (source *EventSource) OnJson(event ServerEvent, commands ...Command) *EventSource {
	return source.handle(event, " as JSON", commands)
}

func (source *EventSource) handle(event ServerEvent, format string, commands []Command) *EventSource {
	source.handlers = append(source.handlers, "on "+string(event)+format+" "+body(commands)+" end")
	return source
}

// HyperscriptFeature declares the stream. Put it in a Definitions script.
func (source *EventSource) HyperscriptFeature() string {
	written := "eventsource " + source.name + " from " + source.address.String()
	if source.credentials {
		written += " with credentials"
	}
	if len(source.handlers) > 0 {
		written += "\n" + strings.Join(source.handlers, "\n")
	}
	return written + "\nend"
}

// Opened connects the stream, when it was closed.
func (source *EventSource) Opened() Value { return plain(source.name + ".open()") }

// Closed disconnects the stream.
func (source *EventSource) Closed() Value { return plain(source.name + ".close()") }
