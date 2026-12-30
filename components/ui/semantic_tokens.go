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
	{TokenSurface, surface(1)},
	{TokenSurfaceSoft, grayStep(2)},
	{TokenSurfaceTint, grayStep(3)},
	{TokenSurfaceStrong, grayStep(4)},
	{TokenSurfaceInverse, grayStep(12)},
	{TokenSurfaceCard, surface(2)},
	{TokenSurfaceError, colorStep("red", 3)},
	{TokenSurfaceWarning, colorStep("orange", 3)},
	{TokenSurfaceSuccess, colorStep("green", 3)},
	{TokenSurfaceInfo, colorStep("blue", 3)},
	{TokenInk, grayStep(12)},
	{TokenInkSoft, grayStep(11)},
	{TokenInkFaint, grayStep(9)},
	{TokenInkInverse, grayStep(1)},
	{TokenInkError, colorStep("red", 11)},
	{TokenInkWarning, colorStep("orange", 11)},
	{TokenInkSuccess, colorStep("green", 11)},
	{TokenInkInfo, colorStep("blue", 11)},
	{TokenEdge, grayStep(6)},
	{TokenEdgeSoft, grayStep(5)},
	{TokenEdgeFaint, grayStep(4)},
	{TokenEdgeStrong, grayStep(7)},
	{TokenEdgeInverse, grayStep(12)},
	{TokenEdgeError, colorStep("red", 7)},
	{TokenEdgeWarning, colorStep("orange", 7)},
	{TokenEdgeSuccess, colorStep("green", 7)},
	{TokenEdgeInfo, colorStep("blue", 7)},
	{TokenHalo, colorStep("blue", 8)},
}

// semanticDeclarations renders the semantic tokens for light or dark mode.
func semanticDeclarations(dark bool) string {
	out := ""
	for _, t := range semanticTokens {
		out += t.token.Property() + ":" + t.value(dark) + ";"
	}
	return out
}
