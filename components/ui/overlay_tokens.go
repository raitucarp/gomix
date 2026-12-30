package ui

// TokenSurfaceScrim dims the page behind a modal overlay, such as the
// backdrop of a dialog or drawer. It is translucent black in both modes,
// a little denser in dark mode.
const TokenSurfaceScrim Token = "surface-scrim"

func init() {
	semanticTokens = append(semanticTokens, struct {
		token Token
		value tokenValue
	}{TokenSurfaceScrim, func(dark bool) string {
		if dark {
			return fixed("black-alpha-600")
		}
		return fixed("black-alpha-400")
	}})
}
