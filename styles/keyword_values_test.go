package styles

import (
	"slices"
	"strings"
)

// keywordValues lists the keywords of properties whose values are keywords
// only, to catch a utility writing a keyword of another property, as in
// pointer-events:fixed or text-wrap:no-wrap.
var keywordValues = map[string][]string{
	"appearance":          {"none", "auto", "base-select"},
	"backface-visibility": {"visible", "hidden"},
	"border-collapse":     {"collapse", "separate"},
	"box-sizing":          {"border-box", "content-box"},
	"caption-side":        {"top", "bottom"},
	"clear":               {"left", "right", "both", "none", "inline-start", "inline-end"},
	"cursor": {
		"auto", "default", "none", "context-menu", "help", "pointer", "progress", "wait",
		"cell", "crosshair", "text", "vertical-text", "alias", "copy", "move", "no-drop",
		"not-allowed", "grab", "grabbing", "all-scroll", "col-resize", "row-resize",
		"n-resize", "e-resize", "s-resize", "w-resize", "ne-resize", "nw-resize",
		"se-resize", "sw-resize", "ew-resize", "ns-resize", "nesw-resize", "nwse-resize",
		"zoom-in", "zoom-out",
	},
	"display": {
		"block", "inline", "inline-block", "flex", "inline-flex", "grid", "inline-grid",
		"contents", "none", "flow-root", "list-item", "table", "inline-table",
		"table-caption", "table-cell", "table-column", "table-column-group",
		"table-footer-group", "table-header-group", "table-row-group", "table-row",
		"-webkit-box",
	},
	"field-sizing":    {"fixed", "content"},
	"float":           {"left", "right", "none", "inline-start", "inline-end"},
	"hyphens":         {"none", "manual", "auto"},
	"isolation":       {"auto", "isolate"},
	"object-fit":      {"contain", "cover", "fill", "none", "scale-down"},
	"overflow":        {"visible", "hidden", "clip", "scroll", "auto"},
	"overflow-x":      {"visible", "hidden", "clip", "scroll", "auto"},
	"overflow-y":      {"visible", "hidden", "clip", "scroll", "auto"},
	"overflow-wrap":   {"normal", "break-word", "anywhere"},
	"pointer-events":  {"auto", "none"},
	"position":        {"static", "relative", "absolute", "fixed", "sticky"},
	"resize":          {"none", "both", "horizontal", "vertical", "block", "inline"},
	"scroll-behavior": {"auto", "smooth"},
	"table-layout":    {"auto", "fixed"},
	"text-transform":  {"none", "uppercase", "lowercase", "capitalize", "full-width", "full-size-kana"},
	"text-wrap":       {"wrap", "nowrap", "balance", "pretty", "stable"},
	"transform-style": {"flat", "preserve-3d"},
	"user-select":     {"none", "text", "all", "auto", "contain"},
	"visibility":      {"visible", "hidden", "collapse"},
	"white-space":     {"normal", "nowrap", "pre", "pre-wrap", "pre-line", "break-spaces"},
	"word-break":      {"normal", "break-all", "keep-all", "break-word", "auto-phrase"},
}

// cssWideKeywords are valid for every property.
var cssWideKeywords = []string{"inherit", "initial", "unset", "revert", "revert-layer"}

// unknownKeyword returns the first word of value that is not a keyword of
// property, for properties listed in keywordValues.
func unknownKeyword(property string, propertyValue string) (string, bool) {
	allowed, listed := keywordValues[property]
	if !listed || strings.Contains(propertyValue, "var(") {
		return "", false
	}
	for _, word := range strings.Fields(propertyValue) {
		if !slices.Contains(allowed, word) && !slices.Contains(cssWideKeywords, word) {
			return word, true
		}
	}
	return "", false
}
