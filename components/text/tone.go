package text

import "github.com/raitucarp/gomix/components/ui"

// Tone is the colour of a text, named by what the text says.
type Tone string

const (
	// ToneMuted is for secondary text, such as descriptions.
	ToneMuted Tone = "muted"
	// ToneSubtle is for the least important text, such as placeholders.
	ToneSubtle Tone = "subtle"
	// ToneError is for errors.
	ToneError Tone = "error"
	// ToneWarning is for warnings.
	ToneWarning Tone = "warning"
	// ToneSuccess is for confirmations.
	ToneSuccess Tone = "success"
	// ToneInfo is for neutral information.
	ToneInfo Tone = "info"
)

// keyTone is the variant key of the tone, rendered as data-tone.
const keyTone ui.VariantKey = "tone"
