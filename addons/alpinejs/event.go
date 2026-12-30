package alpinejs

import (
	"strconv"
	"strings"
)

// Event is a DOM event and its Alpine modifiers, for OnEvent. Build one
// from a constructor such as Click or Keydown and chain modifiers:
// Keydown().Key(KeyEscape).Prevent().
type Event struct {
	name      string
	modifiers []string
}

// Key is a keyboard key, as Alpine names it in key modifiers.
type Key string

const (
	KeyEnter     Key = "enter"
	KeyEscape    Key = "escape"
	KeySpace     Key = "space"
	KeyTab       Key = "tab"
	KeyUp        Key = "up"
	KeyDown      Key = "down"
	KeyLeft      Key = "left"
	KeyRight     Key = "right"
	KeyHome      Key = "home"
	KeyEnd       Key = "end"
	KeyPageUp    Key = "page-up"
	KeyPageDown  Key = "page-down"
	KeyBackspace Key = "backspace"
	KeyDelete    Key = "delete"
	KeyShift     Key = "shift"
	KeyCtrl      Key = "ctrl"
	KeyAlt       Key = "alt"
	KeyMeta      Key = "meta"
)

// EventOf is any event by name, including custom events.
func EventOf(name string) Event { return Event{name: name} }

func Click() Event       { return EventOf("click") }
func DblClick() Event    { return EventOf("dblclick") }
func Keydown() Event     { return EventOf("keydown") }
func Keyup() Event       { return EventOf("keyup") }
func Input() Event       { return EventOf("input") }
func Change() Event      { return EventOf("change") }
func Submit() Event      { return EventOf("submit") }
func Focus() Event       { return EventOf("focus") }
func Blur() Event        { return EventOf("blur") }
func FocusIn() Event     { return EventOf("focusin") }
func FocusOut() Event    { return EventOf("focusout") }
func MouseEnter() Event  { return EventOf("mouseenter") }
func MouseLeave() Event  { return EventOf("mouseleave") }
func PointerDown() Event { return EventOf("pointerdown") }
func Scroll() Event      { return EventOf("scroll") }
func Resize() Event      { return EventOf("resize") }

func (e Event) with(modifier string) Event {
	e.modifiers = append(append([]string{}, e.modifiers...), modifier)
	return e
}

// Outside fires the handler for events outside the element.
func (e Event) Outside() Event { return e.with("outside") }

// Window listens on the window instead of the element.
func (e Event) Window() Event { return e.with("window") }

// Document listens on the document instead of the element.
func (e Event) Document() Event { return e.with("document") }

// Prevent calls preventDefault on the event.
func (e Event) Prevent() Event { return e.with("prevent") }

// Stop calls stopPropagation on the event.
func (e Event) Stop() Event { return e.with("stop") }

// Once removes the listener after it first fires.
func (e Event) Once() Event { return e.with("once") }

// Self fires only for events dispatched on the element itself.
func (e Event) Self() Event { return e.with("self") }

// Passive registers a passive listener.
func (e Event) Passive() Event { return e.with("passive") }

// Capture listens in the capture phase.
func (e Event) Capture() Event { return e.with("capture") }

// Key fires only for the given key; several Key calls combine, as in
// Keydown().Key(KeyShift).Key(KeyEnter).
func (e Event) Key(key Key) Event { return e.with(string(key)) }

// Debounce waits until the event has stopped firing for ms milliseconds.
func (e Event) Debounce(ms int) Event { return e.with("debounce").with(strconv.Itoa(ms) + "ms") }

// Throttle fires at most once every ms milliseconds.
func (e Event) Throttle(ms int) Event { return e.with("throttle").with(strconv.Itoa(ms) + "ms") }

// String renders the event as Alpine writes it after "@", e.g.
// "keydown.escape.prevent".
func (e Event) String() string {
	return strings.Join(append([]string{e.name}, e.modifiers...), ".")
}

// OnEvent runs handler, an Alpine expression, when event fires.
func (a *alpine) OnEvent(event Event, handler string) *alpine {
	a.el.AddAttribute("@"+event.String(), handler)
	return a
}
