package chat

import _ "embed"

// messageStylesheet draws the caret of a message being written, which
// needs keyframes.
//
//go:embed message.css
var messageStylesheet string

// typingStylesheet draws the bouncing dots of the typing indicator.
//
//go:embed typing_indicator.css
var typingStylesheet string

// composerStylesheet sizes the composer's field, over the textarea's own
// size.
//
//go:embed composer.css
var composerStylesheet string
