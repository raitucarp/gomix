package color_picker

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
)

// RootComponent is a colour picker: the native colour input, and the
// picker that replaces it, in a popover or inline.
type RootComponent struct {
	element   *element.HtmlElement
	name      string
	id        string
	label     string
	inline    bool
	swatches  []string
	placement behavior.Placement
	disabled  bool
	options   options
}

// Root renders a colour picker that opens in a popover, starting at black,
// with alpha, writing hex.
func Root() *RootComponent {
	picker := &RootComponent{
		element:   element.Div().Element(),
		placement: behavior.BottomStart,
		options:   options{Value: "#000000", Format: FormatHexadecimal, Alpha: true},
	}
	recipe.Part(picker.element, ui.RootPart)
	picker.render()
	return picker
}

// baseId is the id the picker's own ids derive from.
func (picker *RootComponent) baseId() string {
	if picker.id != "" {
		return picker.id
	}
	hash := fnv.New32a()
	hash.Write([]byte(picker.name))
	return "gomix-color-picker-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// render rebuilds the picker from its settings.
func (picker *RootComponent) render() {
	node := picker.element.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	colorPickerData.Attach(picker.element, picker.options)
	areaValueMessage.Attach(picker.element, messages.Messages.Templates().SaturationAndBrightnessValue())
	id := picker.baseId()

	if picker.label != "" {
		label := element.Span(element.Text(picker.label)).Element()
		label.ChangeTagName("label")
		label.AddAttribute("id", id+"-label")
		label.AddAttribute("for", id)
		recipe.Part(label, partLabel)
		picker.element.Children(label)
	}

	native := element.Input().Type(element.ColorInputType).Element()
	recipe.Part(native, partNativeInput)
	native.AddAttribute("id", id)
	native.AddAttribute("value", nativeValue(picker.options.Value))
	if picker.name != "" {
		native.AddAttribute("name", picker.name)
	}
	if picker.disabled {
		native.AddAttributeBool("disabled")
	}
	nativeInputBinding.Bind(native)
	picker.element.Children(native)

	content := picker.content()
	content.AddAttribute("id", id+"-content")
	if picker.inline {
		content.AddAttributeBool("hidden") // shown once the script runs
		picker.element.Children(content)
		return
	}
	trigger := picker.trigger(id)
	content.AddAttribute("popover", "auto")
	picker.element.Children(trigger, content)
	behavior.Anchor(trigger, content, element.ElementIdentifier(id+"-trigger"), picker.placement)
}

// trigger renders the button that opens the popover: a swatch of the
// colour and its value.
func (picker *RootComponent) trigger(id string) *element.HtmlElement {
	preview := swatch("")
	recipe.Part(preview, partTriggerSwatch)
	triggerSwatchBinding.Bind(preview)

	value := element.Span(element.Text(picker.options.Value)).Element()
	recipe.Part(value, partValueText)
	value.AddAttribute("id", id+"-value")
	valueTextBinding.Bind(value)

	element := element.Button(preview).Type(element.ButtonTypeButton).Element()
	element.Children(value)
	recipe.Part(element, partTrigger)
	element.AddAttribute("popovertarget", id+"-content")
	if picker.label != "" {
		element.Aria("labelledby", id+"-label "+id+"-value")
	}
	if picker.disabled {
		element.AddAttributeBool("disabled")
	}
	element.AddAttributeBool("hidden") // shown once the script runs
	triggerBinding.Bind(element)
	return element
}

// content renders the picker itself: the area, the sliders with the
// eyedropper and a preview, the channel inputs and the swatches.
func (picker *RootComponent) content() *element.HtmlElement {
	sliders := element.Div(channelSlider(channelHue, "Hue", 360)).Element()
	recipe.Part(sliders, partSliders)
	if picker.options.Alpha {
		sliders.Children(channelSlider(channelAlpha, "Alpha", 100))
	}

	preview := swatch("")
	recipe.Part(preview, partTriggerSwatch)
	triggerSwatchBinding.Bind(preview)

	controls := element.Div(eyeDropperTrigger()).Element()
	controls.Children(sliders, preview)
	recipe.Part(controls, partControls)

	element := element.Div(area()).Element()
	recipe.Part(element, partContent)
	element.Role("group")
	element.Aria("label", picker.groupLabel())
	element.Children(controls, channels(picker.options.Format))
	if len(picker.swatches) > 0 {
		element.Children(swatchGroup(picker.swatches))
	}
	contentBinding.Bind(element)
	return element
}

// groupLabel names the picker for assistive technology.
func (picker *RootComponent) groupLabel() string {
	if picker.label != "" {
		return picker.label
	}
	return "Colour picker"
}

// Name names the colour in the submitted form.
func (picker *RootComponent) Name(name string) *RootComponent {
	picker.name = name
	picker.render()
	return picker
}

// Id sets the native input's id; the picker's other ids derive from it.
func (picker *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	picker.id = string(string(id))
	picker.render()
	return picker
}

// Label shows a label above the picker, e.g. "Brand colour".
func (picker *RootComponent) Label(label string) *RootComponent {
	picker.label = label
	picker.render()
	return picker
}

// DefaultValue sets the starting colour: hex ("#eb5e41", or "#eb5e4180"
// with alpha), rgb() or hsl(). Without JavaScript only a hex colour
// reaches the native input.
func (picker *RootComponent) DefaultValue(color string) *RootComponent {
	picker.options.Value = color
	picker.render()
	return picker
}

// Format sets how the colour is submitted and edited; the reader can
// change it in the picker.
func (picker *RootComponent) Format(format Format) *RootComponent {
	picker.options.Format = format
	picker.render()
	return picker
}

// WithoutAlpha keeps the colour opaque, leaving out the alpha slider and
// inputs.
func (picker *RootComponent) WithoutAlpha() *RootComponent {
	picker.options.Alpha = false
	picker.render()
	return picker
}

// Swatches offers preset colours to pick with one click.
func (picker *RootComponent) Swatches(colors ...string) *RootComponent {
	picker.swatches = colors
	picker.render()
	return picker
}

// Inline shows the picker in the page instead of in a popover.
func (picker *RootComponent) Inline() *RootComponent {
	picker.inline = true
	picker.render()
	return picker
}

// Placement sets where the popover opens beside its trigger; the default
// is BottomStart.
func (picker *RootComponent) Placement(placement behavior.Placement) *RootComponent {
	picker.placement = placement
	picker.render()
	return picker
}

// Disabled keeps the colour from changing and out of the submitted form.
func (picker *RootComponent) Disabled() *RootComponent {
	picker.disabled = true
	picker.element.AddAttributeBool("data-disabled")
	picker.render()
	return picker
}

// ReadOnly shows the colour without letting it change.
func (picker *RootComponent) ReadOnly() *RootComponent {
	picker.element.AddAttributeBool("data-readonly")
	return picker
}

// Size sets the picker's size.
func (picker *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(picker.element, ui.KeySize, string(size))
	return picker
}

// Palette sets the colour of the focus rings.
func (picker *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(picker.element, palette)
	return picker
}

// Element returns the colour picker's element.
func (picker *RootComponent) Element() *element.HtmlElement { return picker.element }

// Component returns the colour picker for utility styles.
func (picker *RootComponent) Component() *components.Comp {
	return &components.Comp{El: picker.element}
}
