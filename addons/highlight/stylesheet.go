package highlight

import (
	_ "embed"
	"slices"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/theme"
)

// layout lays out highlighted blocks: lines, line numbers and marked lines.
//
//go:embed highlight.css
var layout string

// stylesheet returns the CSS of highlighted blocks: their layout, the
// colours of the light style and, unless it is the same, of the dark
// style, for the token types used.
func stylesheet(chosen settings, used map[chroma.TokenType]bool) string {
	types := make([]chroma.TokenType, 0, len(used))
	for tokenType := range used {
		types = append(types, tokenType)
	}
	slices.Sort(types)

	same := func(selector string) string { return selector }
	css := layout + "." + containerClass + "{--gomix-highlight-tab-size:" + strconv.Itoa(chosen.tabSize) + "}" +
		colours(styles.Get(string(chosen.light)), types, same)
	if chosen.dark != chosen.light {
		dark := styles.Get(string(chosen.dark))
		css += theme.DarkModeCSS(func(scope theme.DarkModeScope) string {
			return colours(dark, types, scope)
		})
	}
	return "@layer " + components.LayerRecipes + "{" + css + "}"
}

// colours writes the colours of a style: the block's variables and a rule
// per token type, each selector placed in scope.
func colours(style *chroma.Style, types []chroma.TokenType, scope theme.DarkModeScope) string {
	background := style.Get(chroma.Background)
	text := style.Get(chroma.Text)
	marked := style.Get(chroma.LineHighlight)
	numbers := style.Get(chroma.LineNumbers)

	var css strings.Builder
	css.WriteString(scope("." + containerClass))
	css.WriteString("{")
	variable(&css, "surface", background.Background, "transparent")
	variable(&css, "ink", text.Colour, "inherit")
	variable(&css, "marked", marked.Background, "rgb(127 127 127 / 0.15)")
	variable(&css, "marker", firstSet(text.Colour, numbers.Colour), "currentColor")
	variable(&css, "line-number", numbers.Colour, "inherit")
	css.WriteString("}")

	for _, tokenType := range types {
		entry := style.Get(tokenType)
		css.WriteString(scope("." + containerClass + " ." + tokenClass(tokenType)))
		css.WriteString("{color:")
		if entry.Colour.IsSet() && entry.Colour != text.Colour {
			css.WriteString(entry.Colour.String())
		} else {
			css.WriteString("inherit")
		}
		css.WriteString(";font-weight:")
		css.WriteString(choose(entry.Bold == chroma.Yes, "700", "inherit"))
		css.WriteString(";font-style:")
		css.WriteString(choose(entry.Italic == chroma.Yes, "italic", "normal"))
		css.WriteString(";text-decoration:")
		css.WriteString(choose(entry.Underline == chroma.Yes, "underline", "none"))
		css.WriteString("}")
	}
	return css.String()
}

// variable writes a --gomix-highlight-<name> declaration: the colour, or
// fallback when the style does not set it.
func variable(css *strings.Builder, name string, colour chroma.Colour, fallback string) {
	css.WriteString("--gomix-highlight-")
	css.WriteString(name)
	css.WriteString(":")
	if colour.IsSet() {
		css.WriteString(colour.String())
	} else {
		css.WriteString(fallback)
	}
	css.WriteString(";")
}

// firstSet returns the first colour that is set.
func firstSet(colours ...chroma.Colour) chroma.Colour {
	for _, colour := range colours {
		if colour.IsSet() {
			return colour
		}
	}
	return 0
}

// choose returns yes when condition holds and no otherwise.
func choose(condition bool, yes, no string) string {
	if condition {
		return yes
	}
	return no
}
