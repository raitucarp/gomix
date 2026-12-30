package ui

// tokenValue gives a token's value in light or dark mode.
type tokenValue func(dark bool) string

// grayStep is step n of the gray scale in the current mode.
func grayStep(n int) tokenValue {
	return func(dark bool) string { return step("gray", n, dark) }
}

// colorStep is step n of a colour scale in the current mode.
func colorStep(color string, n int) tokenValue {
	return func(dark bool) string { return step(color, n, dark) }
}

// surface is white in light mode and step n of the dark gray scale in dark
// mode.
func surface(n int) tokenValue {
	return func(dark bool) string {
		if dark {
			return step("gray", n, true)
		}
		return fixed("white")
	}
}

// semanticTokens are the semantic tokens in declaration order.
var semanticTokens = []struct {
	token Token
	value tokenValue
}{
	{TokenBg, surface(1)},
	{TokenBgSubtle, grayStep(2)},
	{TokenBgMuted, grayStep(3)},
	{TokenBgEmphasized, grayStep(4)},
	{TokenBgInverted, grayStep(12)},
	{TokenBgPanel, surface(2)},
	{TokenBgError, colorStep("red", 3)},
	{TokenBgWarning, colorStep("orange", 3)},
	{TokenBgSuccess, colorStep("green", 3)},
	{TokenBgInfo, colorStep("blue", 3)},
	{TokenFg, grayStep(12)},
	{TokenFgMuted, grayStep(11)},
	{TokenFgSubtle, grayStep(9)},
	{TokenFgInverted, grayStep(1)},
	{TokenFgError, colorStep("red", 11)},
	{TokenFgWarning, colorStep("orange", 11)},
	{TokenFgSuccess, colorStep("green", 11)},
	{TokenFgInfo, colorStep("blue", 11)},
	{TokenBorder, grayStep(6)},
	{TokenBorderMuted, grayStep(5)},
	{TokenBorderSubtle, grayStep(4)},
	{TokenBorderEmphasized, grayStep(7)},
	{TokenBorderInverted, grayStep(12)},
	{TokenBorderError, colorStep("red", 7)},
	{TokenBorderWarning, colorStep("orange", 7)},
	{TokenBorderSuccess, colorStep("green", 7)},
	{TokenBorderInfo, colorStep("blue", 7)},
	{TokenFocusRing, colorStep("blue", 8)},
}

// semanticDeclarations renders the semantic tokens for light or dark mode.
func semanticDeclarations(dark bool) string {
	out := ""
	for _, t := range semanticTokens {
		out += t.token.Property() + ":" + t.value(dark) + ";"
	}
	return out
}
