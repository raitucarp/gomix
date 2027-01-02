package htmx

import (
	"strings"

	"github.com/raitucarp/gomix"
)

// The attributes of an element in a stream that swaps its events in, and
// of the stream's element, which gomix's htmx extension reads.
const (
	swapOnServerEventAttribute = "data-sse-swap"
	closeEventStreamAttribute  = "hx-sse:close"
)

// streamElement picks the nearest element that connected a stream.
const streamElement Selector = `closest [hx-sse\:connect]`

// messageEvent is the name gomix's htmx extension dispatches a stream's
// unnamed messages by, ServerMessage, on the stream's element.
const messageEvent Event = "sse:message"

// ConnectEventStream opens a stream of server-sent events from address,
// such as an event stream route's Href: hx-sse:connect. The stream's
// unnamed messages, those Send sends, swap into the element, or its
// Target, with its Swap; the elements inside swap in the events they
// name with SwapOnServerEvent, or trigger their requests on them with
// ServerEventOf. It needs ExtensionServerSentEvents, whose script
// ExtensionAddon loads. The stream is a request, with htmx's headers and
// those of Headers, opened again when it ends; given closeOn, the page
// closes it instead when the server sends that event: hx-sse:close. A
// page in another language opens the stream at the address in its
// language, as its links go, so the components the stream sends are in
// the page's language.
func (builder *htmx) ConnectEventStream(address string, closeOn ...gomix.ServerEvent) *htmx {
	if len(closeOn) > 0 {
		builder.attribute(closeEventStreamAttribute, string(closeOn[0]))
	}
	return builder.attribute(connectEventStreamAttribute, address)
}

// SwapOnServerEvent swaps the data of each of these events, of the stream
// an element around it connected, into the element, or its Target, with
// its Swap. An element of the data marked SwapOutOfBand goes to the
// element with its id instead. An unnamed message, ServerMessage, that an
// element swaps in goes nowhere else.
func (builder *htmx) SwapOnServerEvent(events ...gomix.ServerEvent) *htmx {
	names := make([]string, len(events))
	for index, event := range events {
		names[index] = string(event)
	}
	return builder.attribute(swapOnServerEventAttribute, strings.Join(names, ","))
}

// ServerEventOf is the trigger of an event of the stream an element
// around this one connected, for TriggerWith: the element sends its
// request each time the event comes, which htmx dispatches on the
// stream's element.
func ServerEventOf(event gomix.ServerEvent) *TriggerSpecification {
	name := Event(event)
	if event == gomix.ServerMessage {
		name = messageEvent
	}
	return On(name).From(streamElement)
}
