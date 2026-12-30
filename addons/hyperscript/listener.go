package hyperscript

import (
	"strconv"
	"strings"
	"time"
)

// Trigger is something a handler waits for: an event of the browser, an
// event of your own or one of hyperscript's watching events.
type Trigger interface {
	// Name is how hyperscript names it.
	Name() string
}

// Handler is what a handler, Wait, Toggle's Until or a repeat waits for: a
// trigger, and where and how often to listen for it.
type Handler interface {
	// HyperscriptHandler is the hyperscript that names what to wait for.
	HyperscriptHandler() string
}

// QueueStrategy is what a handler does with events that come while it is
// still answering one.
type QueueStrategy string

// The queue strategies.
const (
	// QueueAll answers every event, one after another.
	QueueAll QueueStrategy = "all"
	// QueueFirst answers the first event that came while it was busy.
	QueueFirst QueueStrategy = "first"
	// QueueLast answers the last event that came while it was busy, the
	// default.
	QueueLast QueueStrategy = "last"
	// QueueNone drops events that come while it is busy.
	QueueNone QueueStrategy = "none"
)

// Listen waits for trigger, with the options of its methods.
func Listen(trigger Trigger) *Listener { return &Listener{trigger: trigger} }

// Listener waits for a trigger: where it comes from, which ones count and
// how often to answer.
type Listener struct {
	trigger      Trigger
	frequency    string
	arguments    []PropertyName
	filter       Expression
	count        string
	source       string
	delegate     Expression
	timing       string
	alternatives []*Listener
	queue        QueueStrategy
}

// HyperscriptHandler writes a trigger alone as a handler.
func (event HtmlEvent) HyperscriptHandler() string { return event.Name() }

// Every answers each event at once, even while still answering the last.
func (listener *Listener) Every() *Listener {
	listener.frequency = "every "
	return listener
}

// Once answers only the first event.
func (listener *Listener) Once() *Listener {
	listener.frequency = "first "
	return listener
}

// Taking reads properties of the event, or of its detail, into locals the
// commands read with Argument.
func (listener *Listener) Taking(properties ...PropertyName) *Listener {
	listener.arguments = properties
	return listener
}

// Filter answers only events for which condition is true. The condition
// reads properties of the event as Argument does.
func (listener *Listener) Filter(condition Expression) *Listener {
	listener.filter = condition
	return listener
}

// Count answers only the event with this count, from one.
func (listener *Listener) Count(count int) *Listener {
	listener.count = strconv.Itoa(count)
	return listener
}

// CountBetween answers only the events from first to last, both counted
// from one.
func (listener *Listener) CountBetween(first int, last int) *Listener {
	listener.count = strconv.Itoa(first) + " to " + strconv.Itoa(last)
	return listener
}

// CountFrom answers the event with this count and every one after it.
func (listener *Listener) CountFrom(first int) *Listener {
	listener.count = strconv.Itoa(first) + " and on"
	return listener
}

// From listens on source instead of the element the script belongs to.
func (listener *Listener) From(source Expression) *Listener {
	listener.source = "from " + operand(source)
	return listener
}

// Elsewhere answers events anywhere but on the element the script belongs
// to, such as a click outside a menu.
func (listener *Listener) Elsewhere() *Listener {
	listener.source = "from elsewhere"
	return listener
}

// Within answers only events on the elements of container that are inside
// the element the script belongs to.
func (listener *Listener) Within(container Expression) *Listener {
	listener.delegate = container
	return listener
}

// Debounced answers only once events have stopped coming for wait.
func (listener *Listener) Debounced(wait time.Duration) *Listener {
	listener.timing = "debounced at " + Duration(wait).source
	return listener
}

// Throttled answers at most one event each interval.
func (listener *Listener) Throttled(interval time.Duration) *Listener {
	listener.timing = "throttled at " + Duration(interval).source
	return listener
}

// Or answers other with the same commands.
func (listener *Listener) Or(other *Listener) *Listener {
	listener.alternatives = append(listener.alternatives, other)
	return listener
}

// Queue says what to do with events that come while the handler is busy.
func (listener *Listener) Queue(strategy QueueStrategy) *Listener {
	listener.queue = strategy
	return listener
}

// HyperscriptHandler is the hyperscript that names what to wait for.
func (listener *Listener) HyperscriptHandler() string {
	written := []string{listener.specification()}
	for _, alternative := range listener.alternatives {
		written = append(written, "or "+alternative.specification())
	}
	if listener.queue != "" {
		written = append(written, "queue "+string(listener.queue))
	}
	return strings.Join(written, " ")
}

// specification writes one trigger with its options.
func (listener *Listener) specification() string {
	written := listener.frequency + listener.trigger.Name()
	if len(listener.arguments) > 0 {
		names := make([]string, len(listener.arguments))
		for index, argument := range listener.arguments {
			names[index] = string(argument)
		}
		written += "(" + strings.Join(names, ", ") + ")"
	}
	if having, isSuffixed := listener.trigger.(interface{ suffix() string }); isSuffixed {
		written += having.suffix()
	}
	if listener.filter != nil {
		written += "[" + listener.filter.HyperscriptExpression() + "]"
	}
	for _, option := range []string{listener.count, listener.source} {
		if option != "" {
			written += " " + option
		}
	}
	if listener.delegate != nil {
		written += " in " + operand(listener.delegate)
	}
	if listener.timing != "" {
		written += " " + listener.timing
	}
	return written
}

// Argument is a property of the event a handler or Wait took with Taking.
func Argument(property PropertyName) Value { return plain(string(property)) }
