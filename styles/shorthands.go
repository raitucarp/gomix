package styles

// longhandsOf lists the properties each shorthand sets. A logical
// shorthand (margin-inline) counts as a longhand of the physical one
// (margin), since both set the same box sides.
var longhandsOf = map[string][]string{
	"animation": {
		"animation-name", "animation-duration", "animation-timing-function", "animation-delay",
		"animation-iteration-count", "animation-direction", "animation-fill-mode",
		"animation-play-state", "animation-composition", "animation-timeline",
	},
	"background": {
		"background-color", "background-image", "background-position", "background-size",
		"background-repeat", "background-attachment", "background-origin", "background-clip",
	},
	"background-position": {"background-position-x", "background-position-y"},

	"border": {
		"border-width", "border-style", "border-color", "border-image",
		"border-top", "border-right", "border-bottom", "border-left",
		"border-inline", "border-block",
	},
	"border-width": {
		"border-top-width", "border-right-width", "border-bottom-width", "border-left-width",
		"border-inline-width", "border-block-width",
	},
	"border-style": {
		"border-top-style", "border-right-style", "border-bottom-style", "border-left-style",
		"border-inline-style", "border-block-style",
	},
	"border-color": {
		"border-top-color", "border-right-color", "border-bottom-color", "border-left-color",
		"border-inline-color", "border-block-color",
	},
	"border-top":    {"border-top-width", "border-top-style", "border-top-color"},
	"border-right":  {"border-right-width", "border-right-style", "border-right-color"},
	"border-bottom": {"border-bottom-width", "border-bottom-style", "border-bottom-color"},
	"border-left":   {"border-left-width", "border-left-style", "border-left-color"},
	"border-inline": {
		"border-inline-width", "border-inline-style", "border-inline-color",
		"border-inline-start", "border-inline-end",
	},
	"border-block": {
		"border-block-width", "border-block-style", "border-block-color",
		"border-block-start", "border-block-end",
	},
	"border-inline-width": {"border-inline-start-width", "border-inline-end-width"},
	"border-inline-style": {"border-inline-start-style", "border-inline-end-style"},
	"border-inline-color": {"border-inline-start-color", "border-inline-end-color"},
	"border-block-width":  {"border-block-start-width", "border-block-end-width"},
	"border-block-style":  {"border-block-start-style", "border-block-end-style"},
	"border-block-color":  {"border-block-start-color", "border-block-end-color"},
	"border-inline-start": {"border-inline-start-width", "border-inline-start-style", "border-inline-start-color"},
	"border-inline-end":   {"border-inline-end-width", "border-inline-end-style", "border-inline-end-color"},
	"border-block-start":  {"border-block-start-width", "border-block-start-style", "border-block-start-color"},
	"border-block-end":    {"border-block-end-width", "border-block-end-style", "border-block-end-color"},
	"border-image":        {"border-image-source", "border-image-slice", "border-image-width", "border-image-outset", "border-image-repeat"},
	"border-radius": {
		"border-top-left-radius", "border-top-right-radius",
		"border-bottom-right-radius", "border-bottom-left-radius",
		"border-start-start-radius", "border-start-end-radius",
		"border-end-start-radius", "border-end-end-radius",
	},

	"column-rule":            {"column-rule-width", "column-rule-style", "column-rule-color"},
	"columns":                {"column-width", "column-count"},
	"contain-intrinsic-size": {"contain-intrinsic-width", "contain-intrinsic-height"},
	"container":              {"container-name", "container-type"},
	"flex":                   {"flex-grow", "flex-shrink", "flex-basis"},
	"flex-flow":              {"flex-direction", "flex-wrap"},
	"font": {
		"font-style", "font-variant", "font-weight", "font-stretch", "font-size",
		"line-height", "font-family", "font-size-adjust", "font-kerning",
		"font-optical-sizing", "font-variation-settings", "font-feature-settings",
	},
	"font-variant": {
		"font-variant-caps", "font-variant-numeric", "font-variant-ligatures",
		"font-variant-east-asian", "font-variant-alternates", "font-variant-position",
		"font-variant-emoji",
	},
	"gap":           {"row-gap", "column-gap"},
	"grid":          {"grid-template", "grid-auto-rows", "grid-auto-columns", "grid-auto-flow"},
	"grid-template": {"grid-template-rows", "grid-template-columns", "grid-template-areas"},
	"grid-area":     {"grid-row", "grid-column"},
	"grid-row":      {"grid-row-start", "grid-row-end"},
	"grid-column":   {"grid-column-start", "grid-column-end"},
	"inset":         {"top", "right", "bottom", "left", "inset-inline", "inset-block"},
	"inset-inline":  {"inset-inline-start", "inset-inline-end"},
	"inset-block":   {"inset-block-start", "inset-block-end"},
	"list-style":    {"list-style-type", "list-style-position", "list-style-image"},
	"margin":        {"margin-top", "margin-right", "margin-bottom", "margin-left", "margin-inline", "margin-block"},
	"margin-inline": {"margin-inline-start", "margin-inline-end"},
	"margin-block":  {"margin-block-start", "margin-block-end"},
	"mask": {
		"mask-image", "mask-mode", "mask-position", "mask-size", "mask-repeat",
		"mask-origin", "mask-clip", "mask-composite",
	},
	"offset":              {"offset-position", "offset-path", "offset-distance", "offset-rotate", "offset-anchor"},
	"outline":             {"outline-color", "outline-style", "outline-width"},
	"overflow":            {"overflow-x", "overflow-y", "overflow-inline", "overflow-block"},
	"overscroll-behavior": {"overscroll-behavior-x", "overscroll-behavior-y", "overscroll-behavior-inline", "overscroll-behavior-block"},
	"padding":             {"padding-top", "padding-right", "padding-bottom", "padding-left", "padding-inline", "padding-block"},
	"padding-inline":      {"padding-inline-start", "padding-inline-end"},
	"padding-block":       {"padding-block-start", "padding-block-end"},
	"place-content":       {"align-content", "justify-content"},
	"place-items":         {"align-items", "justify-items"},
	"place-self":          {"align-self", "justify-self"},
	"scroll-margin": {
		"scroll-margin-top", "scroll-margin-right", "scroll-margin-bottom", "scroll-margin-left",
		"scroll-margin-inline", "scroll-margin-block",
	},
	"scroll-margin-inline": {"scroll-margin-inline-start", "scroll-margin-inline-end"},
	"scroll-margin-block":  {"scroll-margin-block-start", "scroll-margin-block-end"},
	"scroll-padding": {
		"scroll-padding-top", "scroll-padding-right", "scroll-padding-bottom", "scroll-padding-left",
		"scroll-padding-inline", "scroll-padding-block",
	},
	"scroll-padding-inline": {"scroll-padding-inline-start", "scroll-padding-inline-end"},
	"scroll-padding-block":  {"scroll-padding-block-start", "scroll-padding-block-end"},
	"text-decoration":       {"text-decoration-line", "text-decoration-style", "text-decoration-color", "text-decoration-thickness"},
	"text-emphasis":         {"text-emphasis-style", "text-emphasis-color"},
	"text-wrap":             {"text-wrap-mode", "text-wrap-style"},
	"transition": {
		"transition-property", "transition-duration", "transition-timing-function",
		"transition-delay", "transition-behavior",
	},
	"white-space": {"white-space-collapse", "text-wrap-mode"},
}

// shorthandDepth is the number of shorthands above each property: 0 for
// margin, 1 for margin-inline, 2 for margin-inline-start. Properties no
// shorthand sets are missing, which reads as 0.
var shorthandDepth = func() map[string]int {
	depth := map[string]int{}
	var deepen func(property string, level int)
	deepen = func(property string, level int) {
		for _, longhand := range longhandsOf[property] {
			if depth[longhand] < level+1 {
				depth[longhand] = level + 1
				deepen(longhand, level+1)
			}
		}
	}
	for shorthand := range longhandsOf {
		deepen(shorthand, depth[shorthand])
	}
	return depth
}()
