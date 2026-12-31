package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs the chat draws: the composer's send button and the delivery
// status of a message.
const (
	Send       Name = "send"
	Clock      Name = "clock"
	CheckCheck Name = "check-check"
)

func init() {
	defaults[Send] = lu.LuSendHorizontal
	defaults[Clock] = lu.LuClock
	defaults[CheckCheck] = lu.LuCheckCheck
}
