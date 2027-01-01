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

// serverEventFieldValue takes out of an event's name or id what would end
// its line, and the NUL character, for which a browser drops an id.
var serverEventFieldValue = strings.NewReplacer("\r", "", "\n", "", "\x00", "")

// serverEventText writes an event as an event stream carries it: its
// name, unless it is ServerMessage, its id, if it has one, then each line
// of data, then a blank line.
func serverEventText(event ServerEvent, id ServerEventID, data []byte) []byte {
	var text bytes.Buffer
	if event != ServerMessage {
		text.WriteString("event: " + serverEventFieldValue.Replace(string(event)) + "\n")
	}
	if kept := ServerEventID(serverEventFieldValue.Replace(string(id))); kept != noServerEventID {
		text.WriteString("id: " + string(kept) + "\n")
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
