package carousel

import (
	"strconv"
	"time"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is a carousel: the region holding the slides and their
// controls.
type RootComponent struct {
	element    *element.HtmlElement
	group      *element.HtmlElement
	control    *element.HtmlElement
	indicators *element.HtmlElement
	autoplay   *element.HtmlElement
	options    carouselOptions
}

// Root renders a carousel of items, one slide to a page, with previous and
// next buttons and an indicator per slide.
func Root(items ...*ItemComponent) *RootComponent {
	group := element.Div().Element()
	recipe.Part(group, partItemGroup)
	group.AddAttribute("tabindex", "0")
	group.Aria("live", "polite")
	itemGroupBinding.Bind(group)
	for index, item := range items {
		item.element.AddAttribute("data-index", strconv.Itoa(index))
		item.element.AriaTranslation("label", messages.Messages.SlideOf(index+1, len(items)))
		group.Children(item.element)
	}

	indicators := element.Div().Element()
	recipe.Part(indicators, partIndicatorGroup)
	for index := range items {
		indicators.Children(newIndicator(index))
	}
	control := element.Div(
		newTrigger(partPrevTrigger, ui.GlyphChevronLeft, messages.Messages.PreviousSlide(), previousBinding),
		indicators,
		newTrigger(partNextTrigger, ui.GlyphChevronRight, messages.Messages.NextSlide(), nextBinding),
	).Element()
	recipe.Part(control, partControl)
	control.AddAttributeBool("x-cloak") // the controls only work once the behaviour runs

	element := element.Div(group, control).Element()
	recipe.Part(element, ui.RootPart)
	element.Role("region")
	element.Aria("roledescription", "carousel")
	element.AriaTranslation("label", messages.Messages.Carousel())

	carousel := &RootComponent{
		element: element, group: group, control: control, indicators: indicators,
		options: carouselOptions{Count: len(items), SlidesPerPage: 1},
	}
	carousel.update()
	return carousel
}

// newTrigger renders the previous or next button.
func newTrigger(part string, theGlyph ui.GlyphName, label i18n.Phrase, binding behavior.ScriptBinding) *element.HtmlElement {
	element := element.Button(glyph.Render(theGlyph)).Element()
	recipe.Part(element, part)
	element.AddAttribute("type", "button")
	element.AriaTranslation("label", label)
	binding.Bind(element)
	return element
}

// newIndicator renders the button that shows slide index.
func newIndicator(index int) *element.HtmlElement {
	element := element.Button().Element()
	recipe.Part(element, partIndicator)
	element.AddAttribute("type", "button")
	element.AddAttribute("data-index", strconv.Itoa(index))
	element.AriaTranslation("label", messages.Messages.GoToSlide(index+1))
	if index == 0 {
		element.Aria("current", "true")
		element.AddAttributeBool("data-current")
	}
	indicatorBinding.Bind(element)
	return element
}

// update renders the behaviour's options, and hides the indicators of
// positions the slides cannot stop at: with several slides to a page, the
// last slides only ever show on the final page.
func (carousel *RootComponent) update() {
	carouselData.Attach(carousel.element, carousel.options)
	last := max(0, carousel.options.Count-carousel.options.SlidesPerPage)
	for child := carousel.indicators.GetNode().FirstChild; child != nil; child = child.NextSibling {
		indicator := element.CreateElementByNode(child)
		index, _ := strconv.Atoi(indicator.GetAttribute("data-index"))
		if index > last {
			indicator.AddAttributeBool("hidden")
		} else {
			indicator.RemoveAttribute("hidden")
		}
	}
}

// Label names the carousel for assistive technology, which announces it
// as a carousel; it is "Carousel" by default.
func (carousel *RootComponent) Label(label string) *RootComponent {
	carousel.element.Aria("label", label)
	return carousel
}

// Loop goes from the last slide back to the first, and the other way.
func (carousel *RootComponent) Loop() *RootComponent {
	carousel.options.Loop = true
	carousel.update()
	return carousel
}

// Autoplay moves to the next slide every delay, looping at the end. It
// pauses while the pointer or focus is on the carousel, and a pause button
// is added first among the controls, as the WAI-ARIA pattern asks.
func (carousel *RootComponent) Autoplay(delay time.Duration) *RootComponent {
	carousel.options.Autoplay = delay.Milliseconds()
	carousel.options.Loop = true
	if carousel.autoplay == nil {
		pause, play := glyph.Render(glyph.Pause), glyph.Render(glyph.Play)
		recipe.Part(pause, partAutoplayGlyph)
		recipe.Part(play, partAutoplayGlyph)
		autoplayGlyphBinding.Bind(pause)
		autoplayGlyphBinding.Bind(play)
		pause.AddAttributeBool("hidden")
		carousel.autoplay = element.Button(pause, play).Element()
		recipe.Part(carousel.autoplay, partAutoplayTrigger)
		carousel.autoplay.AddAttribute("type", "button")
		carousel.autoplay.AriaTranslation("label", messages.Messages.StartSlideRotation())
		autoplayBinding.Bind(carousel.autoplay)
		startRotationMessage.Attach(carousel.element, messages.Messages.Templates().StartSlideRotation())
		stopRotationMessage.Attach(carousel.element, messages.Messages.Templates().StopSlideRotation())
		node := carousel.control.GetNode()
		node.InsertBefore(carousel.autoplay.GetNode(), node.FirstChild)
	}
	carousel.update()
	return carousel
}

// SlidesPerPage shows count slides at once.
func (carousel *RootComponent) SlidesPerPage(count int) *RootComponent {
	carousel.options.SlidesPerPage = max(1, count)
	carousel.element.Style(styles.CSSProperty("--"+slidesPerPageName, strconv.Itoa(carousel.options.SlidesPerPage)))
	carousel.update()
	return carousel
}

// Spacing sets the space between slides, in steps of the theme's spacing
// scale; four by default.
func (carousel *RootComponent) Spacing(steps int) *RootComponent {
	carousel.element.Style(styles.CSSProperty("--"+spacingName, spacing(steps)))
	return carousel
}

// Vertical stacks the slides in a column, scrolled up and down. Give the
// carousel a height.
func (carousel *RootComponent) Vertical() *RootComponent {
	recipe.Set(carousel.element, ui.KeyOrientation, string(ui.OrientationVertical))
	return carousel
}

// HideIndicators leaves out the indicators, keeping the previous and next
// buttons.
func (carousel *RootComponent) HideIndicators() *RootComponent {
	carousel.indicators.AddAttributeBool("hidden")
	return carousel
}

// Palette sets the colours of the current indicator and the focus ring.
func (carousel *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(carousel.element, palette)
	return carousel
}

// Element returns the carousel's element.
func (carousel *RootComponent) Element() *element.HtmlElement { return carousel.element }

// Component returns the carousel for utility styles.
func (carousel *RootComponent) Component() *components.Comp {
	return &components.Comp{El: carousel.element}
}
