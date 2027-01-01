package gomix

// ServerEventID names an event a stream sends, such as the number of a
// chat message, so a browser that loses the stream can resume it: it opens
// the stream again with the id of the last event it read, which the
// handler reads with LastEventID and sends what came after. Line breaks
// and NUL characters are left out of an id, as a browser would not keep
// it otherwise.
type ServerEventID string

// noServerEventID is the id of an event sent without one.
const noServerEventID ServerEventID = ""
