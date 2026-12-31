package hyperscript

// Me is the element the script belongs to.
func Me() Value { return plain("me") }

// You is the element a Tell command points at, inside it.
func You() Value { return plain("you") }

// Body is the page's body.
func Body() Value { return plain("body") }

// Cookies are the page's cookies: read and write one with At, given its
// name as Words.
func Cookies() Value { return plain("cookies") }

// Clipboard is the system clipboard, read and written.
func Clipboard() Place { return place("clipboard") }

// Selection is the text the reader has selected.
func Selection() Value { return plain("selection") }

// It is the result of the command before, such as the response a fetch
// gives, and the item a collection operator is looking at.
func It() Value { return plain("it") }

// CurrentEvent is the event a handler is answering.
func CurrentEvent() Value { return plain("event") }

// EventTarget is the element the current event happened on.
func EventTarget() Value { return plain("target") }

// EventDetail is the detail a custom event carries.
func EventDetail() Value { return plain("detail") }

// EventSender is the element that sent the current custom event.
func EventSender() Value { return plain("sender") }

// Window is the browser window.
func Window() Value { return plain("window") }

// Document is the page's document.
func Document() Value { return plain("document") }
