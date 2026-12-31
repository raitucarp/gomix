package hyperscript

// Name is the event's name, as a page's scripts know it.
func (event HtmlEvent) Name() string { return string(event) }
