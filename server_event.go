package gomix

import (
	"bytes"
	"strings"
)

// ServerEvent is the name of an event an event stream sends: declare it
// once, as a constant, for the stream that sends it and the page that
// listens, through htmx or hyperscript.
type ServerEvent string

// ServerMessage is the event a stream sends when it names none, and the
// one a page listens to when it names none.
const ServerMessage ServerEvent = "message"

// serverEventText writes an event as an event stream carries it: its
// name, unless it is ServerMessage, then each line of data, then a blank
// line.
func serverEventText(event ServerEvent, data []byte) []byte {
	var text bytes.Buffer
	if event != ServerMessage {
		name := strings.NewReplacer("\r", "", "\n", "").Replace(string(event))
		text.WriteString("event: " + name + "\n")
	}
	lines := bytes.ReplaceAll(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), []byte("\r"), []byte("\n"))
	for line := range bytes.SplitSeq(lines, []byte("\n")) {
		text.WriteString("data: ")
		text.Write(line)
		text.WriteString("\n")
	}
	text.WriteString("\n")
	return text.Bytes()
}

// heartbeatText is a comment line, which the browser reads and ignores:
// it shows a connection that died, and keeps proxies from closing one
// that is quiet.
const heartbeatText = ":\n\n"
