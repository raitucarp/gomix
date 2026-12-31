package hyperscript

// FetchFormat is what Fetch makes of the answer it gets.
type FetchFormat string

// The formats a fetch can give.
const (
	FetchText     FetchFormat = "text"
	FetchJson     FetchFormat = "JSON"
	FetchHtml     FetchFormat = "HTML"
	FetchResponse FetchFormat = "Response"
)

// Options of a fetch, for Fetch's Options.
const (
	FetchMethod      PropertyName = "method"
	FetchHeaders     PropertyName = "headers"
	FetchBody        PropertyName = "body"
	FetchCredentials PropertyName = "credentials"
	FetchTimeout     PropertyName = "timeout"
	FetchMode        PropertyName = "mode"
	FetchCache       PropertyName = "cache"
)

// Fetch asks for url and keeps the answer, as text unless As says
// otherwise, as It.
func Fetch(url Expression) *FetchCommand { return &FetchCommand{url: url} }

// FetchCommand asks the server for something.
type FetchCommand struct {
	url        Expression
	format     string
	options    []Field
	doNotThrow bool
}

// As makes format of the answer.
func (fetch *FetchCommand) As(format FetchFormat) *FetchCommand {
	fetch.format = string(format)
	return fetch
}

// Converted makes the answer into conversion.
func (fetch *FetchCommand) Converted(conversion Conversion) *FetchCommand {
	fetch.format = string(conversion)
	return fetch
}

// Options asks with these options of a request, such as its method and
// body.
func (fetch *FetchCommand) Options(options ...Field) *FetchCommand {
	fetch.options = options
	return fetch
}

// DoNotThrow carries on when the server answers with an error status.
func (fetch *FetchCommand) DoNotThrow() *FetchCommand {
	fetch.doNotThrow = true
	return fetch
}

// HyperscriptCommand is the hyperscript that fetches.
func (fetch *FetchCommand) HyperscriptCommand() string {
	written := "fetch " + operand(fetch.url)
	if fetch.format != "" {
		written += " as " + fetch.format
	}
	if len(fetch.options) > 0 {
		written += " " + Object(fetch.options...).source
	}
	if fetch.doNotThrow {
		written += " do not throw"
	}
	return written
}
