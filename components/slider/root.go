package slider

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"

	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a slider: its native inputs, the track drawn over them,
// and optionally a label, the value text and marks.
type RootComponent struct {
	element     *element.HtmlElement
	values      []float64
	name        string
	id          string
	label       string
	showValue   bool
	marks       []mark
	disabled    bool
	orientation behavior.Orientation
	options     options
}

// Root renders a slider from 0 to 100 in steps of 1, starting at 50.
func Root() *RootComponent {
	slider := &RootComponent{
		element:     element.Div().Element(),
		values:      []float64{50},
		orientation: ui.OrientationHorizontal,
		options:     options{Minimum: 0, Maximum: 100, Step: 1, Orientation: ui.OrientationHorizontal},
	}
	recipe.Part(slider.element, ui.RootPart)
	slider.render()
	return slider
}

// render rebuilds the slider from its settings.
func (slider *RootComponent) render() {
	node := slider.element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}

	mode := modeSingle
	if slider.isRange() {
		mode = modeRange
	}
	recipe.Set(slider.element, keyMode, mode)
	recipe.Set(slider.element, ui.KeyOrientation, string(slider.orientation))
	slider.options.Orientation = slider.orientation
	sliderData.Attach(slider.element, slider.options)

	if slider.label != "" || slider.showValue {
		slider.element.Children(slider.header())
	}

	control := element.Div().Element()
	recipe.Part(control, partControl)
	controlBinding.Bind(control)
	for index := range slider.values {
		control.Children(slider.input(index))
	}
	control.Children(slider.track())
	if len(slider.marks) > 0 {
		group := element.Div().Element()
		recipe.Part(group, partMarkerGroup)
		group.Aria("hidden", "true")
		for _, point := range slider.marks {
			group.Children(slider.marker(point))
		}
		control.Children(group)
	}
	slider.element.Children(control)
}

func (slider *RootComponent) isRange() bool { return len(slider.values) > 1 }

// inputId is the id of the input at index; the label points at the first.
func (slider *RootComponent) inputId(index int) string {
	id := slider.id
	if id == "" {
		hash := fnv.New32a()
		hash.Write([]byte(slider.name))
		id = "gomix-slider-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
	}
	if index > 0 {
		return id + "-end"
	}
	return id
}

// endLabels name the ends of a range for assistive technology.
func (slider *RootComponent) endLabels() [2]i18n.Phrase {
	if slider.label == "" {
		return [2]i18n.Phrase{messages.Messages.Minimum(), messages.Messages.Maximum()}
	}
	return [2]i18n.Phrase{messages.Messages.NamedMinimum(slider.label), messages.Messages.NamedMaximum(slider.label)}
}

// header renders the label and the value text above the track.
func (slider *RootComponent) header() *element.HtmlElement {
	header := element.Div().Element()
	recipe.Part(header, partHeader)
	if slider.label != "" {
		label := element.Span(element.Text(slider.label)).Element()
		label.ChangeTagName("label")
		label.AddAttribute("for", slider.inputId(0))
		recipe.Part(label, partLabel)
		header.Children(label)
	}
	if slider.showValue {
		values := make([]string, len(slider.values))
		ids := make([]string, len(slider.values))
		for index, value := range slider.values {
			values[index] = formatNumber(value)
			ids[index] = slider.inputId(index)
		}
		output := element.Span(element.Text(strings.Join(values, " – "))).Element()
		output.ChangeTagName("output")
		output.AddAttribute("for", strings.Join(ids, " "))
		recipe.Part(output, partValueText)
		valueTextBinding.Bind(output)
		header.Children(output)
	}
	return header
}

// input renders the native range input for the value at index.
func (slider *RootComponent) input(index int) *element.HtmlElement {
	input := element.Input().Type(element.RangeInputType).Element()
	recipe.Part(input, partInput)
	input.AddAttribute("data-index", strconv.Itoa(index))
	input.AddAttribute("id", slider.inputId(index))
	if slider.name != "" {
		input.AddAttribute("name", slider.name)
	}
	input.AddAttribute("min", formatNumber(slider.options.Minimum))
	input.AddAttribute("max", formatNumber(slider.options.Maximum))
	input.AddAttribute("step", formatNumber(slider.options.Step))
	input.AddAttribute("value", formatNumber(slider.values[index]))
	if slider.isRange() {
		input.AriaTranslation("label", slider.endLabels()[index])
	}
	if slider.orientation == ui.OrientationVertical {
		input.Aria("orientation", string(ui.OrientationVertical))
	}
	if slider.disabled {
		input.AddAttributeBool("disabled")
	}
	inputBinding.Bind(input)
	return input
}

// track renders the drawn track, its filled range and a thumb per value,
// hidden until the behaviour script places them.
func (slider *RootComponent) track() *element.HtmlElement {
	track := element.Div().Element()
	recipe.Part(track, partTrack)
	track.AddAttributeBool("hidden")
	trackBinding.Bind(track)

	filled := element.Div().Element()
	recipe.Part(filled, partRange)
	rangeBinding.Bind(filled)
	track.Children(filled)

	for index := range slider.values {
		thumb := element.Div().Element()
		recipe.Part(thumb, partThumb)
		thumb.AddAttribute("data-index", strconv.Itoa(index))
		thumbBinding.Bind(thumb)
		track.Children(thumb)
	}
	return track
}

// Name names the slider in the submitted form. A range submits both ends
// under it, the lower first.
func (slider *RootComponent) Name(name string) *RootComponent {
	slider.name = name
	slider.render()
	return slider
}

// Id sets the first input's id; a range's second input adds "-end".
func (slider *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	slider.id = string(string(id))
	slider.render()
	return slider
}

// Label shows a label above the track, e.g. "Volume".
func (slider *RootComponent) Label(label string) *RootComponent {
	slider.label = label
	slider.render()
	return slider
}

// ShowValue shows the current value, or both ends of a range, above the
// track.
func (slider *RootComponent) ShowValue() *RootComponent {
	slider.showValue = true
	slider.render()
	return slider
}

// DefaultValue sets the starting value; two values make a range slider
// with a thumb at each end.
func (slider *RootComponent) DefaultValue(values ...float64) *RootComponent {
	switch {
	case len(values) == 0:
		return slider
	case len(values) > 2:
		values = values[:2]
	}
	if len(values) == 2 && values[0] > values[1] {
		values[0], values[1] = values[1], values[0]
	}
	slider.values = values
	slider.render()
	return slider
}

// Minimum sets the lowest value.
func (slider *RootComponent) Minimum(minimum float64) *RootComponent {
	slider.options.Minimum = minimum
	slider.render()
	return slider
}

// Maximum sets the highest value.
func (slider *RootComponent) Maximum(maximum float64) *RootComponent {
	slider.options.Maximum = maximum
	slider.render()
	return slider
}

// Step sets the interval between values.
func (slider *RootComponent) Step(step float64) *RootComponent {
	if step > 0 {
		slider.options.Step = step
	}
	slider.render()
	return slider
}

// LargeStep sets how far Page Up and Page Down move a range thumb; the
// default is a tenth of the range.
func (slider *RootComponent) LargeStep(step float64) *RootComponent {
	slider.options.LargeStep = step
	slider.render()
	return slider
}

// MinimumStepsBetween keeps a range's ends at least count steps apart.
func (slider *RootComponent) MinimumStepsBetween(count int) *RootComponent {
	slider.options.MinimumStepsBetween = count
	slider.render()
	return slider
}

// Marks labels points along the track with their values.
func (slider *RootComponent) Marks(values ...float64) *RootComponent {
	for _, value := range values {
		slider.marks = append(slider.marks, mark{value: value, label: formatNumber(value)})
	}
	slider.render()
	return slider
}

// Mark labels a point along the track, e.g. Mark(0, "Off"); an empty label
// draws only the dot.
func (slider *RootComponent) Mark(value float64, label string) *RootComponent {
	slider.marks = append(slider.marks, mark{value: value, label: label})
	slider.render()
	return slider
}

// Orientation lays the track out across (OrientationHorizontal, the
// default) or upright (OrientationVertical).
func (slider *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	if orientation != ui.OrientationVertical {
		orientation = ui.OrientationHorizontal
	}
	slider.orientation = orientation
	slider.render()
	return slider
}

// Disabled keeps the value from changing and out of the submitted form.
func (slider *RootComponent) Disabled() *RootComponent {
	slider.disabled = true
	slider.element.AddAttributeBool("data-disabled")
	slider.render()
	return slider
}

// Variant sets the look of the thumbs.
func (slider *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(slider.element, ui.KeyVariant, string(variant))
	return slider
}

// Size sets the slider's size.
func (slider *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(slider.element, ui.KeySize, string(size))
	return slider
}

// Palette sets the colour of the filled range and the thumbs.
func (slider *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(slider.element, palette)
	return slider
}

// Element returns the slider's element.
func (slider *RootComponent) Element() *element.HtmlElement { return slider.element }

// Component returns the slider for utility styles.
func (slider *RootComponent) Component() *components.Comp {
	return &components.Comp{El: slider.element}
}
