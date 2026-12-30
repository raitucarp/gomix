package highlight

import (
	"strconv"

	"golang.org/x/net/html"
)

// The attributes that tell a wrapped line how deep it is indented, so its
// continuation lines up under its own text instead of the block's edge.
const (
	indentTabsAttribute   = "data-indent-tabs"
	indentSpacesAttribute = "data-indent-spaces"
)

// The deepest indentation the stylesheet has rules for; a line indented
// further hangs as if it were indented this much.
const (
	maximumIndentTabs   = 12
	maximumIndentSpaces = 24
)

// indentOf counts the tabs and spaces a line starts with.
func indentOf(line []segment) (tabs int, spaces int) {
	for _, s := range line {
		for _, character := range s.text {
			switch character {
			case '\t':
				tabs++
			case ' ':
				spaces++
			default:
				return min(tabs, maximumIndentTabs), min(spaces, maximumIndentSpaces)
			}
		}
	}
	// A line of only whitespace has no text to hang under.
	return 0, 0
}

// markIndent records on a line's span how deep the line is indented.
func markIndent(lineSpan *html.Node, line []segment) {
	tabs, spaces := indentOf(line)
	if tabs > 0 {
		lineSpan.Attr = append(lineSpan.Attr, html.Attribute{Key: indentTabsAttribute, Val: strconv.Itoa(tabs)})
	}
	if spaces > 0 {
		lineSpan.Attr = append(lineSpan.Attr, html.Attribute{Key: indentSpacesAttribute, Val: strconv.Itoa(spaces)})
	}
}
