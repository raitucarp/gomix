package ui

// TokenBgBackdrop dims the page behind a modal overlay, such as the
// backdrop of a dialog or drawer. It is translucent black in both modes,
// a little denser in dark mode.
const TokenBgBackdrop Token = "bg-backdrop"

// TokenBackgroundBackdrop is the long name of TokenBgBackdrop.
const TokenBackgroundBackdrop = TokenBgBackdrop

func init() {
	semanticTokens = append(semanticTokens, struct {
		token Token
		value tokenValue
	}{TokenBgBackdrop, func(dark bool) string {
		if dark {
			return fixed("black-alpha-600")
		}
		return fixed("black-alpha-400")
	}})
}
