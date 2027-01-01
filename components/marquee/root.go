package marquee

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
	"time"
)

// RootComponent is a marquee.
type RootComponent struct {
	element  *element.HtmlElement
	viewport *element.HtmlElement
	content  *element.HtmlElement
}

// Root renders a marquee that scrolls its items past in a loop. Each item
// is wrapped in an Item part unless it already is one.
func Root(items ...components.IsComponent) *RootComponent {
	group := element.Div().Element()
	recipe.Part(group, partGroup)
	for _, item := range items {
		if wrapped, isItem := item.(*ItemComponent); isItem {
			group.Children(wrapped.element)
			continue
		}
		group.Children(Item(item).element)
	}
	clone := behavior.DetachedCopy(group)
	clone.AddAttribute("data-clone", "")
	clone.AddAttribute("aria-hidden", "true")
	clone.AddAttributeBool("inert")

	content := element.Div(group, clone).Element()
	recipe.Part(content, partContent)
	viewport := element.Div(content).Element()
	recipe.Part(viewport, partViewport)

	element := element.Div(viewport).Element()
	recipe.Part(element, ui.RootPart)
	element.Role("region")
	element.AddAttribute("aria-roledescription", "marquee")
	return &RootComponent{element: element, viewport: viewport, content: content}
}

// Label names the marquee for assistive technology, such as "Our
// customers".
func (marquee *RootComponent) Label(text string) *RootComponent {
	marquee.element.Aria("label", text)
	return marquee
}

// Orientation sets the direction the content moves: across, the default,
// or up. A vertical marquee is 16rem tall unless utility styles size its
// viewport.
func (marquee *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	recipe.Set(marquee.element, ui.KeyOrientation, string(orientation))
	return marquee
}

// Spacing sets the space between items.
func (marquee *RootComponent) Spacing(spacing Spacing) *RootComponent {
	recipe.Set(marquee.element, keySpacing, string(spacing))
	return marquee
}

// Duration sets how long one loop takes, 20 seconds unless set: longer is
// slower.
func (marquee *RootComponent) Duration(duration time.Duration) *RootComponent {
	seconds := strconv.FormatFloat(duration.Seconds(), 'f', -1, 64)
	marquee.element.CSSProperty("--gomix-marquee-duration", seconds+"s")
	return marquee
}

// Reverse moves the content the other way: right, or down.
func (marquee *RootComponent) Reverse() *RootComponent {
	recipe.Set(marquee.element, keyReverse, on)
	return marquee
}

// Paused starts the marquee still. A script, such as a play button's, can
// set it moving by setting data-paused to "false" on the marquee's
// content.
func (marquee *RootComponent) Paused() *RootComponent {
	recipe.Set(marquee.element, keyPaused, on)
	return marquee
}

// Edges fades the content out at both ends of the marquee.
func (marquee *RootComponent) Edges() *RootComponent {
	recipe.Set(marquee.element, keyEdges, on)
	return marquee
}

// Element returns the marquee's element.
func (marquee *RootComponent) Element() *element.HtmlElement { return marquee.element }

// Component returns the marquee for utility styles.
func (marquee *RootComponent) Component() *components.Comp {
	return &components.Comp{El: marquee.element}
}

// Viewport returns the viewport for utility styles, such as the height of
// a vertical marquee.
func (marquee *RootComponent) Viewport() *components.Comp {
	return &components.Comp{El: marquee.viewport}
}
