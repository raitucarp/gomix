package icon

import "github.com/raitucarp/gomix/components"

// FromStylesheet draws the icon from the page's shared stylesheet instead
// of its markup. The icon's drawing goes into the stylesheet once, as a
// mask painted in the colour of the text, so it follows the text colour, a
// hover and dark mode, and stays visible in forced colours mode. The markup
// keeps an empty span with the icon's classes and data attributes, so its
// size, colour, rotation and spin still apply.
//
// It suits a decorative icon in one colour repeated across pages, such as
// the icons of a site's navigation. An icon with a Label keeps its svg,
// since a mask in a stylesheet is never announced; so does an icon with
// colours of its own, such as a Flat Color Icons one, whose colours a mask
// would lose.
func (icon *RootComponent) FromStylesheet() *RootComponent {
	icon.element.AddAttribute(components.StylesheetDrawingAttribute, string(components.StylesheetDrawingInPlace))
	return icon
}

// BeforeParent draws the icon from the page's shared stylesheet, as
// FromStylesheet does, and shows it as the ::before of the element holding
// it, leaving no element of its own: a link holding the icon and its label
// keeps only its address, its class and the label. The icon must be the
// first thing in that element, or it is drawn in place as FromStylesheet
// draws it.
//
// The drawing is as big as the text of that element, 1em square. Its size,
// colour, rotation and spin are not kept; size it, or space it from the
// label, by styling the element's ::before, as with Before.
func (icon *RootComponent) BeforeParent() *RootComponent {
	icon.element.AddAttribute(components.StylesheetDrawingAttribute, string(components.StylesheetDrawingBeforeParent))
	return icon
}
