package ui

// Token is a gomix design token, a CSS custom property named --gomix-<name>.
type Token string

// Property returns the custom property name, e.g. "--gomix-surface".
func (t Token) Property() string { return "--gomix-" + string(t) }

// Var returns a reference to the token, e.g. "var(--gomix-surface)".
func (t Token) Var() string { return "var(" + t.Property() + ")" }

// Value makes a token usable wherever a style takes a value, as in
// BgColor(TokenPaletteFill) or BorderColor(TokenEdge).
func (t Token) Value() string { return t.Var() }

// Semantic tokens: colours named by role, with light and dark values.
const (
	TokenSurface        Token = "surface"
	TokenSurfaceSoft    Token = "surface-soft"
	TokenSurfaceTint    Token = "surface-tint"
	TokenSurfaceStrong  Token = "surface-strong"
	TokenSurfaceInverse Token = "surface-inverse"
	TokenSurfaceCard    Token = "surface-card"
	TokenSurfaceError   Token = "surface-error"
	TokenSurfaceWarning Token = "surface-warning"
	TokenSurfaceSuccess Token = "surface-success"
	TokenSurfaceInfo    Token = "surface-info"
	TokenInk            Token = "ink"
	TokenInkSoft        Token = "ink-soft"
	TokenInkFaint       Token = "ink-faint"
	TokenInkInverse     Token = "ink-inverse"
	TokenInkError       Token = "ink-error"
	TokenInkWarning     Token = "ink-warning"
	TokenInkSuccess     Token = "ink-success"
	TokenInkInfo        Token = "ink-info"
	TokenEdge           Token = "edge"
	TokenEdgeSoft       Token = "edge-soft"
	TokenEdgeFaint      Token = "edge-faint"
	TokenEdgeStrong     Token = "edge-strong"
	TokenEdgeInverse    Token = "edge-inverse"
	TokenEdgeError      Token = "edge-error"
	TokenEdgeWarning    Token = "edge-warning"
	TokenEdgeSuccess    Token = "edge-success"
	TokenEdgeInfo       Token = "edge-info"
	TokenHalo           Token = "halo"
)

// Palette tokens: colours of the palette in effect (see Palette).
const (
	TokenPaletteFill          Token = "palette-fill"
	TokenPaletteFillHover     Token = "palette-fill-hover"
	TokenPaletteOnFill        Token = "palette-on-fill"
	TokenPaletteInk           Token = "palette-ink"
	TokenPaletteSurfaceSoft   Token = "palette-surface-soft"
	TokenPaletteSurfaceTint   Token = "palette-surface-tint"
	TokenPaletteSurfaceStrong Token = "palette-surface-strong"
	TokenPaletteEdge          Token = "palette-edge"
	TokenPaletteHalo          Token = "palette-halo"
)
