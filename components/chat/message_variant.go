package chat

import (
	"github.com/raitucarp/gomix/components/ui"
)

// MessageVariant is the look of a message.
type MessageVariant string

const (
	// Bubble sets each message in a bubble, the other person's at the
	// start of the log and the reader's own at the end, as in a messenger.
	Bubble MessageVariant = "bubble"
	// Plain sets every message as text at the start of the log, as in a
	// team chat or an assistant's transcript.
	Plain MessageVariant = "plain"
)

// direction is which side of the conversation a message comes from.
type direction string

const (
	// incoming is a message from someone else.
	incoming direction = "incoming"
	// outgoing is a message from the reader.
	outgoing direction = "outgoing"
)

// keyDirection is the variant key of a message's direction.
const keyDirection ui.VariantKey = "direction"
