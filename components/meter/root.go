package meter

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"math"
	"strconv"
)

// RootComponent is a meter with its label and value text.
type RootComponent struct {
	element   *element.HtmlElement
	track     *element.HtmlElement
	valueText *ValueTextComponent
	value     float64
	minimum   float64
	maximum   float64
}

// Root renders a meter from 0 to 100 at 0, with parts: a Label, a ValueText,
// or both.
func Root(parts ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	track := element.Meter(element.Text("")).Element()
	recipe.Part(track, partTrack)

	meter := &RootComponent{element: theElement, track: track, maximum: 100}
	for _, part := range parts {
		switch part := part.(type) {
		case *LabelComponent:
			id := labelID(part.element)
			part.element.Id(element.ElementIdentifier(id))
			track.AriaLabelledBy(element.ElementIdentifier(id))
		case *ValueTextComponent:
			meter.valueText = part
		}
		theElement.Children(part.Element())
	}
	theElement.Children(track)
	meter.render()
	return meter
}

// labelID names a label after its content, so the name is stable across
// renders.
func labelID(label *element.HtmlElement) string {
	hash := fnv.New32a()
	hash.Write([]byte(label.Render()))
	return "gomix-meter-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// Value sets the measured value, between Min and Max.
func (meter *RootComponent) Value(value float64) *RootComponent {
	meter.value = value
	meter.render()
	return meter
}

// Min sets the lowest value; it is 0 unless set.
func (meter *RootComponent) Min(minimum float64) *RootComponent {
	meter.minimum = minimum
	meter.render()
	return meter
}

// Max sets the highest value; it is 100 unless set.
func (meter *RootComponent) Max(maximum float64) *RootComponent {
	meter.maximum = maximum
	meter.render()
	return meter
}

// Low sets the top of the low range.
func (meter *RootComponent) Low(low float64) *RootComponent {
	meter.track.AddAttribute("low", number(low))
	return meter
}

// High sets the bottom of the high range.
func (meter *RootComponent) High(high float64) *RootComponent {
	meter.track.AddAttribute("high", number(high))
	return meter
}

// Optimum sets the best value. In the same range as it, a value is
// optimal; one range away, suboptimal; two ranges away, critical.
func (meter *RootComponent) Optimum(optimum float64) *RootComponent {
	meter.track.AddAttribute("optimum", number(optimum))
	return meter
}

// AriaLabel names a meter that has no Label, for assistive technology.
func (meter *RootComponent) AriaLabel(text string) *RootComponent {
	meter.track.AriaLabel(text)
	return meter
}

// render writes the range and value to the gauge and the value text.
func (meter *RootComponent) render() {
	meter.track.AddAttribute("min", number(meter.minimum))
	meter.track.AddAttribute("max", number(meter.maximum))
	meter.track.AddAttribute("value", number(meter.value))

	if meter.valueText == nil || meter.valueText.custom {
		return
	}
	text := meter.valueText.element
	node := text.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	if span := meter.maximum - meter.minimum; span > 0 {
		text.Children(element.Text(number(math.Round((meter.value-meter.minimum)/span*100)) + "%"))
	}
}

// number formats a value the shortest way, as HTML attributes take it.
func number(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// Variant sets the meter's look.
func (meter *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(meter.element, ui.KeyVariant, string(variant))
	return meter
}

// Size sets the gauge's thickness and the size of its text.
func (meter *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(meter.element, ui.KeySize, string(size))
	return meter
}

// Palette sets the colour of an optimal value.
func (meter *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(meter.element, palette)
	return meter
}

// Element returns the meter's element.
func (meter *RootComponent) Element() *element.HtmlElement { return meter.element }

// Component returns the meter for utility styles.
func (meter *RootComponent) Component() *components.Comp { return &components.Comp{El: meter.element} }
