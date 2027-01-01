package progress

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"math"
	"strconv"
)

// RootComponent is a progress bar with its label and value text.
type RootComponent struct {
	element   *element.HtmlElement
	track     *element.HtmlElement
	valueText *ValueTextComponent
	value     float64
	maximum   float64
	known     bool
}

// Root renders an indeterminate progress bar with parts: a Label, a
// ValueText, or both. Value makes it determinate.
func Root(parts ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	track := element.Progress(element.Text("")).Element()
	recipe.Part(track, partTrack)

	progress := &RootComponent{element: theElement, track: track, maximum: 100}
	for _, part := range parts {
		switch part := part.(type) {
		case *LabelComponent:
			id := labelID(part.element)
			part.element.Id(element.ElementIdentifier(id))
			track.AriaLabelledBy(element.ElementIdentifier(id))
		case *ValueTextComponent:
			progress.valueText = part
		}
		theElement.Children(part.Element())
	}
	theElement.Children(track)
	progress.render()
	return progress
}

// labelID names a label after its content, so the name is stable across
// renders.
func labelID(label *element.HtmlElement) string {
	hash := fnv.New32a()
	hash.Write([]byte(label.Render()))
	return "gomix-progress-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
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

// AriaLabel names a bar that has no Label, for assistive technology.
func (progress *RootComponent) AriaLabel(text string) *RootComponent {
	progress.track.AriaLabel(text)
	return progress
}

// render writes the value to the bar and the value text.
func (progress *RootComponent) render() {
	progress.track.AddAttribute("max", number(progress.maximum))
	progress.track.RemoveAttribute("value")
	state := "indeterminate"
	if progress.known {
		progress.track.AddAttribute("value", number(progress.value))
		state = "loading"
		if progress.value >= progress.maximum {
			state = "complete"
		}
	}
	progress.element.AddAttribute("data-state", state)

	if progress.valueText == nil || progress.valueText.custom {
		return
	}
	text := progress.valueText.element
	node := text.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	if progress.known && progress.maximum > 0 {
		text.Children(element.Text(number(math.Round(progress.value/progress.maximum*100)) + "%"))
	}
}

// number formats a value the shortest way, as HTML attributes take it.
func number(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// Variant sets the bar's look.
func (progress *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(progress.element, ui.KeyVariant, string(variant))
	return progress
}

// Size sets the bar's thickness and the size of its text.
func (progress *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(progress.element, ui.KeySize, string(size))
	return progress
}

// Shape sets the bar's corners.
func (progress *RootComponent) Shape(shape Shape) *RootComponent {
	recipe.Set(progress.element, keyShape, string(shape))
	return progress
}

// Palette sets the colour of the filled part of the bar.
func (progress *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(progress.element, palette)
	return progress
}

// Striped draws diagonal stripes over the filled part of the bar.
func (progress *RootComponent) Striped() *RootComponent {
	recipe.Set(progress.element, keyStriped, "true")
	return progress
}

// Animated draws moving stripes over the filled part of the bar.
func (progress *RootComponent) Animated() *RootComponent {
	recipe.Set(progress.element, keyStriped, "true")
	recipe.Set(progress.element, keyAnimated, "true")
	return progress
}

// Element returns the progress bar's element.
func (progress *RootComponent) Element() *element.HtmlElement { return progress.element }

// Component returns the progress bar for utility styles.
func (progress *RootComponent) Component() *components.Comp {
	return &components.Comp{El: progress.element}
}
