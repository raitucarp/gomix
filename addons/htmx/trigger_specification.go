package htmx

import (
	"strconv"
	"strings"
	"time"
)

// TriggerSpecification is one entry of hx-trigger: an event, or a polling
// interval, and its modifiers.
type TriggerSpecification struct {
	event     string
	filter    string
	modifiers []string
}

// On triggers the request on an event.
func On(event Event) *TriggerSpecification {
	return &TriggerSpecification{event: string(event)}
}

// Every polls: it sends the request once per interval.
func Every(interval time.Duration) *TriggerSpecification {
	return &TriggerSpecification{event: "every " + formatDuration(interval)}
}

// modifier adds one modifier to the specification.
func (trigger *TriggerSpecification) modifier(word string) *TriggerSpecification {
	trigger.modifiers = append(trigger.modifiers, word)
	return trigger
}

// Filter sends the request only when expression, evaluated against the
// event, is true, such as "ctrlKey" or "key=='Enter'".
func (trigger *TriggerSpecification) Filter(expression string) *TriggerSpecification {
	trigger.filter = expression
	return trigger
}

// Once triggers the request only the first time.
func (trigger *TriggerSpecification) Once() *TriggerSpecification {
	return trigger.modifier("once")
}

// Changed triggers the request only when the element's value has changed.
func (trigger *TriggerSpecification) Changed() *TriggerSpecification {
	return trigger.modifier("changed")
}

// Delay waits until the events pause for delay, then sends one request.
func (trigger *TriggerSpecification) Delay(delay time.Duration) *TriggerSpecification {
	return trigger.modifier("delay:" + formatDuration(delay))
}

// Throttle sends at most one request per interval.
func (trigger *TriggerSpecification) Throttle(interval time.Duration) *TriggerSpecification {
	return trigger.modifier("throttle:" + formatDuration(interval))
}

// From listens for the event on other elements.
func (trigger *TriggerSpecification) From(selector Selector) *TriggerSpecification {
	return trigger.modifier("from:" + string(selector))
}

// FromDocument listens for the event on the document.
func (trigger *TriggerSpecification) FromDocument() *TriggerSpecification {
	return trigger.modifier("from:document")
}

// FromWindow listens for the event on the window.
func (trigger *TriggerSpecification) FromWindow() *TriggerSpecification {
	return trigger.modifier("from:window")
}

// EventTarget triggers the request only when the event's target matches
// css, for events that bubble up from children.
func (trigger *TriggerSpecification) EventTarget(css string) *TriggerSpecification {
	return trigger.modifier("target:" + css)
}

// Consume stops the event from reaching htmx requests on parent elements.
func (trigger *TriggerSpecification) Consume() *TriggerSpecification {
	return trigger.modifier("consume")
}

// Queue chooses which events to keep while a request is in flight.
func (trigger *TriggerSpecification) Queue(policy QueuePolicy) *TriggerSpecification {
	return trigger.modifier("queue:" + string(policy))
}

// Root is the element whose visible area Intersect measures against,
// instead of the viewport.
func (trigger *TriggerSpecification) Root(css string) *TriggerSpecification {
	return trigger.modifier("root:" + css)
}

// Threshold is how much of the element, from 0 to 1, must be visible for
// Intersect to fire.
func (trigger *TriggerSpecification) Threshold(fraction float64) *TriggerSpecification {
	return trigger.modifier("threshold:" + strconv.FormatFloat(fraction, 'f', -1, 64))
}

// String writes the specification as hx-trigger reads it.
func (trigger *TriggerSpecification) String() string {
	words := []string{trigger.event}
	if trigger.filter != "" {
		words[0] += "[" + trigger.filter + "]"
	}
	words = append(words, trigger.modifiers...)
	return strings.Join(words, " ")
}
