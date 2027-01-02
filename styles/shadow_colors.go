package styles

import (
	"fmt"
	"strings"
)

// shadowsColoredBy rewrites a list of shadows so that the colour property
// color, when an element sets it, replaces the colour of each shadow, as
// Tailwind CSS does: with --shadow-color, "0 1px 2px rgb(0 0 0 / 0.05)"
// becomes "0 1px 2px var(--shadow-color, rgb(0 0 0 / 0.05))". A shadow
// without a colour takes the current colour, as CSS draws it. What is not a
// shadow, such as a custom property holding a whole list, is left as it is.
func shadowsColoredBy(shadows string, color Prop) string {
	return rewriteShadows(shadows, color, false)
}

// insetShadowsColoredBy rewrites a list of shadows as shadowsColoredBy
// does, and draws each inside the element's edge.
func insetShadowsColoredBy(shadows string, color Prop) string {
	return rewriteShadows(shadows, color, true)
}

func rewriteShadows(shadows string, color Prop, inset bool) string {
	list := splitOutsideParentheses(shadows, func(character rune) bool { return character == ',' })
	for index, shadow := range list {
		list[index] = rewriteShadow(strings.TrimSpace(shadow), color, inset)
	}
	return strings.Join(list, ", ")
}

// rewriteShadow rewrites one shadow: its offsets, blur and spread, with
// an optional inset keyword, and its colour.
func rewriteShadow(shadow string, color Prop, inset bool) string {
	parts := splitOutsideParentheses(shadow, func(character rune) bool {
		return character == ' ' || character == '\t' || character == '\n'
	})
	lengths, colorAt, isInset := 0, -1, false
	for index, part := range parts {
		switch {
		case part == "inset":
			isInset = true
		case isShadowLength(part):
			lengths++
		default:
			colorAt = index
		}
	}
	if lengths < 2 {
		return shadow
	}
	if colorAt < 0 {
		parts = append(parts, fmt.Sprintf("var(%s, currentcolor)", color))
	} else {
		parts[colorAt] = fmt.Sprintf("var(%s, %s)", color, parts[colorAt])
	}
	if inset && !isInset {
		parts = append([]string{"inset"}, parts...)
	}
	return strings.Join(parts, " ")
}

// isShadowLength reports whether part of a shadow is one of its lengths: a
// number, or a calculation.
func isShadowLength(part string) bool {
	for _, function := range []string{"calc(", "min(", "max(", "clamp("} {
		if strings.HasPrefix(part, function) {
			return true
		}
	}
	return strings.ContainsAny(part[:1], "0123456789.+-")
}

// splitOutsideParentheses splits text at each character isSeparator
// accepts outside parentheses, dropping empty parts, so the commas and
// spaces inside rgb(0 0 0 / 0.1) stay in their part.
func splitOutsideParentheses(text string, isSeparator func(rune) bool) []string {
	var parts []string
	depth, start := 0, 0
	for index, character := range text {
		switch {
		case character == '(':
			depth++
		case character == ')':
			depth--
		case depth == 0 && isSeparator(character):
			if part := text[start:index]; strings.TrimSpace(part) != "" {
				parts = append(parts, part)
			}
			start = index + 1
		}
	}
	if part := text[start:]; strings.TrimSpace(part) != "" {
		parts = append(parts, part)
	}
	return parts
}
