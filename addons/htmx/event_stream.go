package htmx

import (
	"strings"

	"github.com/raitucarp/gomix"
)

// ConnectEventStream opens a stream of server-sent events from address,
// such as an event stream route's Href, for the elements inside to swap
// in with SwapOnServerEvent or to trigger on with ServerEventOf:
// sse-connect. It turns on ExtensionServerSentEvents, whose script
// ExtensionAddon loads. The browser opens the stream again when it ends;
// given closeOn, the page closes it instead when the server sends that
// event: sse-close. A page in another language opens the stream at the
// address in its language, as its links go, so the components the stream
// sends are in the page's language.
func (builder *htmx) ConnectEventStream(address string, closeOn ...gomix.ServerEvent) *htmx {
	builder.addExtensions(ExtensionServerSentEvents)
	if len(closeOn) > 0 {
		builder.attribute("sse-close", string(closeOn[0]))
	}
	return builder.attribute(connectEventStreamAttribute, address)
}

// SwapOnServerEvent swaps the data of each of these events into the
// element, or its hx-target, with its hx-swap: sse-swap. An element of
// the data marked SwapOutOfBand goes to the element with its id instead.
func (builder *htmx) SwapOnServerEvent(events ...gomix.ServerEvent) *htmx {
	names := make([]string, len(events))
	for index, event := range events {
		names[index] = string(event)
	}
	return builder.attribute("sse-swap", strings.Join(names, ","))
}

// ServerEventOf is the trigger of an event the stream an element around
// this one connected sends, for Trigger or On: the element sends its
// request each time the event comes.
func ServerEventOf(event gomix.ServerEvent) Event { return Event("sse:" + string(event)) }
