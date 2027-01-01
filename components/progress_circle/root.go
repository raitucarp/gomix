package progress_circle

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"math"
	"strconv"
)

// RootComponent is a progress circle with its label and value text.
type RootComponent struct {
	element     *element.HtmlElement
	circle      *element.HtmlElement
	rangeCircle *element.HtmlElement
	valueText   *ValueTextComponent
	value       float64
	maximum     float64
	known       bool
}

// Root renders an indeterminate progress circle with parts: a ValueText
// inside the ring, a Label beside it, or both. Value makes it
// determinate.
func Root(parts ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	circle := element.Div().Element()
	recipe.Part(circle, partCircle)
	circle.Role("progressbar")
	circle.Aria("valuemin", "0")
	svg, rangeCircle := ring()
	circle.Children(svg)

	progress := &RootComponent{element: theElement, circle: circle, rangeCircle: rangeCircle, maximum: 100}
	var label *LabelComponent
	for _, part := range parts {
		switch part := part.(type) {
		case *LabelComponent:
			label = part
			id := labelID(part.element)
			part.element.Id(element.ElementIdentifier(id))
			circle.Aria("labelledby", id)
		case *ValueTextComponent:
			progress.valueText = part
			circle.Children(part.element)
		default:
			circle.Children(part.Element())
		}
	}
	theElement.Children(circle)
	if label != nil {
		theElement.Children(label.element)
	}
	progress.render()
	return progress
}

// labelID names a label after its content, so the name is stable across
// renders.
func labelID(label *element.HtmlElement) string {
	hash := fnv.New32a()
	hash.Write([]byte(label.Render()))
	return "gomix-progress-circle-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// Value sets how much is done, out of Max.
func (progress *RootComponent) Value(value float64) *RootComponent {
	progress.value, progress.known = value, true
	progress.render()
	return progress
}

// Max sets the value at which the task is done; it is 100 unless set.
func (progress *RootComponent) Max(maximum float64) *RootComponent {
	progress.maximum = maximum
	progress.render()
	return progress
}

// AriaLabel names a circle that has no Label, for assistive technology.
func (progress *RootComponent) AriaLabel(text string) *RootComponent {
	progress.circle.Aria("label", text)
	return progress
}

// Rounded rounds the ends of the range.
func (progress *RootComponent) Rounded() *RootComponent {
	progress.rangeCircle.AddAttribute("stroke-linecap", "round")
	return progress
}

// render writes the value to the ring, the ARIA attributes and the value
// text.
func (progress *RootComponent) render() {
	percent := 25.0
	state := "indeterminate"
	progress.circle.Aria("valuemax", number(progress.maximum))
	progress.circle.RemoveAttribute("aria-valuenow")
	if progress.known && progress.maximum > 0 {
		percent = math.Max(0, math.Min(100, progress.value/progress.maximum*100))
		state = "loading"
		if percent >= 100 {
			state = "complete"
		}
		progress.circle.Aria("valuenow", number(progress.value))
	}
	progress.element.AddAttribute("data-state", state)
	progress.rangeCircle.AddAttribute("stroke-dasharray", number(percent)+" 100")

	if progress.valueText == nil || progress.valueText.custom {
		return
	}
	text := progress.valueText.element
	node := text.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	if state != "indeterminate" {
		text.Children(element.Text(number(math.Round(percent)) + "%"))
	}
}

// number formats a value the shortest way, as attributes take it.
func number(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// Size sets the circle's size and the thickness of its ring.
func (progress *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(progress.element, ui.KeySize, string(size))
	return progress
}

// Palette sets the colour of the range.
func (progress *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(progress.element, palette)
	return progress
}

// Element returns the progress circle's element.
func (progress *RootComponent) Element() *element.HtmlElement { return progress.element }

// Component returns the progress circle for utility styles.
func (progress *RootComponent) Component() *components.Comp {
	return &components.Comp{El: progress.element}
}
