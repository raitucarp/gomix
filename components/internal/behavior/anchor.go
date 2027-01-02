package behavior

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// Placement is where an anchored element sits relative to its anchor.
type Placement string

const (
	Top         Placement = "top"
	TopStart    Placement = "top-start"
	TopEnd      Placement = "top-end"
	Bottom      Placement = "bottom"
	BottomStart Placement = "bottom-start"
	BottomEnd   Placement = "bottom-end"
	Left        Placement = "left"
	LeftStart   Placement = "left-start"
	LeftEnd     Placement = "left-end"
	Right       Placement = "right"
	RightStart  Placement = "right-start"
	RightEnd    Placement = "right-end"
)

// positionAreas maps each placement to its CSS position-area. A start or
// end alignment along the top or bottom follows the writing direction
// (x-start is the right edge in Arabic), as the arrow does.
var positionAreas = map[Placement]string{
	Top:         "top",
	TopStart:    "top span-x-end",
	TopEnd:      "top span-x-start",
	Bottom:      "bottom",
	BottomStart: "bottom span-x-end",
	BottomEnd:   "bottom span-x-start",
	Left:        "left",
	LeftStart:   "left span-bottom",
	LeftEnd:     "left span-top",
	Right:       "right",
	RightStart:  "right span-bottom",
	RightEnd:    "right span-top",
}

// Anchor places content next to anchor at placement, giving anchor the id
// anchorID. content becomes absolutely positioned, its inset and margin reset
// so the popover defaults (inset: 0, margin: auto) do not pull it away.
// Browsers with CSS anchor positioning place it, flipping to the other side
// when there is no room; elsewhere the gomixAnchor magic does. content must
// be inside an Alpine scope. Anchoring again, to change the placement,
// replaces the earlier position rather than adding to it.
func Anchor(anchor *element.HtmlElement, content *element.HtmlElement, anchorID element.ElementIdentifier, placement Placement) {
	area, ok := positionAreas[placement]
	if !ok {
		placement, area = Bottom, positionAreas[Bottom]
	}
	name := "--gomix-anchor-" + anchorID

	anchor.AddAttribute("id", string(anchorID))
	restyle(anchor, styles.AnchorName(string(name)))
	restyle(content,
		styles.Absolute(),
		styles.InsetAuto(),
		styles.M(0),
		styles.PositionAnchor(string(name)),
		styles.PositionArea(area),
		styles.PositionTryFallbacks("flip-block", "flip-inline"),
	)
	content.AddAttribute("data-placement", string(placement))
	alpinejs.Alpine(content).Init(anchorMagic.call(string(placement), anchorID))
}
