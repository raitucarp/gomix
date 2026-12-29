package ui

// Token is a gomix design token, a CSS custom property named --gomix-<name>.
type Token string

// Property returns the custom property name, e.g. "--gomix-bg".
func (t Token) Property() string { return "--gomix-" + string(t) }

// Var returns a reference to the token, e.g. "var(--gomix-bg)".
func (t Token) Var() string { return "var(" + t.Property() + ")" }

// Value makes a token usable wherever a style takes a value, as in
// BgColor(TokenPaletteSolid) or BorderColor(TokenBorder).
func (t Token) Value() string { return t.Var() }

// Semantic tokens: colours named by role, with light and dark values.
const (
	TokenBg               Token = "bg"
	TokenBgSubtle         Token = "bg-subtle"
	TokenBgMuted          Token = "bg-muted"
	TokenBgEmphasized     Token = "bg-emphasized"
	TokenBgInverted       Token = "bg-inverted"
	TokenBgPanel          Token = "bg-panel"
	TokenBgError          Token = "bg-error"
	TokenBgWarning        Token = "bg-warning"
	TokenBgSuccess        Token = "bg-success"
	TokenBgInfo           Token = "bg-info"
	TokenFg               Token = "fg"
	TokenFgMuted          Token = "fg-muted"
	TokenFgSubtle         Token = "fg-subtle"
	TokenFgInverted       Token = "fg-inverted"
	TokenFgError          Token = "fg-error"
	TokenFgWarning        Token = "fg-warning"
	TokenFgSuccess        Token = "fg-success"
	TokenFgInfo           Token = "fg-info"
	TokenBorder           Token = "border"
	TokenBorderMuted      Token = "border-muted"
	TokenBorderSubtle     Token = "border-subtle"
	TokenBorderEmphasized Token = "border-emphasized"
	TokenBorderInverted   Token = "border-inverted"
	TokenBorderError      Token = "border-error"
	TokenBorderWarning    Token = "border-warning"
	TokenBorderSuccess    Token = "border-success"
	TokenBorderInfo       Token = "border-info"
	TokenFocusRing        Token = "focus-ring"
)

// Palette tokens: colours of the palette in effect (see Palette).
const (
	TokenPaletteSolid      Token = "palette-solid"
	TokenPaletteSolidHover Token = "palette-solid-hover"
	TokenPaletteContrast   Token = "palette-contrast"
	TokenPaletteFg         Token = "palette-fg"
	TokenPaletteSubtle     Token = "palette-subtle"
	TokenPaletteMuted      Token = "palette-muted"
	TokenPaletteEmphasized Token = "palette-emphasized"
	TokenPaletteBorder     Token = "palette-border"
	TokenPaletteFocusRing  Token = "palette-focus-ring"
)

// Long names for the Chakra-style shortcut tokens above.
const (
	TokenBackground           = TokenBg
	TokenBackgroundSubtle     = TokenBgSubtle
	TokenBackgroundMuted      = TokenBgMuted
	TokenBackgroundEmphasized = TokenBgEmphasized
	TokenBackgroundInverted   = TokenBgInverted
	TokenBackgroundPanel      = TokenBgPanel
	TokenBackgroundError      = TokenBgError
	TokenBackgroundWarning    = TokenBgWarning
	TokenBackgroundSuccess    = TokenBgSuccess
	TokenBackgroundInfo       = TokenBgInfo
	TokenForeground           = TokenFg
	TokenForegroundMuted      = TokenFgMuted
	TokenForegroundSubtle     = TokenFgSubtle
	TokenForegroundInverted   = TokenFgInverted
	TokenForegroundError      = TokenFgError
	TokenForegroundWarning    = TokenFgWarning
	TokenForegroundSuccess    = TokenFgSuccess
	TokenForegroundInfo       = TokenFgInfo
	TokenPaletteForeground    = TokenPaletteFg
)
