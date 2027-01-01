package color_picker

import (
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// channelField describes the input for one channel: its name, the letter
// shown beside it, and its range (none for the hex input).
type channelField struct {
	channel string
	letter  string
	label   string
	maximum string
}

// channelFields lists the inputs each format shows.
var channelFields = []struct {
	format Format
	fields []channelField
}{
	{FormatHexadecimal, []channelField{
		{"hex", "#", "Hex", ""},
		{"alpha", "A", "Alpha", "100"},
	}},
	{FormatRgb, []channelField{
		{"red", "R", "Red", "255"},
		{"green", "G", "Green", "255"},
		{"blue", "B", "Blue", "255"},
		{"alpha", "A", "Alpha", "100"},
	}},
	{FormatHsl, []channelField{
		{"hue", "H", "Hue", "360"},
		{"saturation", "S", "Saturation", "100"},
		{"lightness", "L", "Lightness", "100"},
		{"alpha", "A", "Alpha", "100"},
	}},
}

// formatNames are the choices of the format select.
var formatNames = map[Format]string{FormatHexadecimal: "HEX", FormatRgb: "RGB", FormatHsl: "HSL"}

// channels renders the format select and, per format, the inputs for its
// channels; the behaviour script shows the group of the chosen format.
func channels(selected Format) *element.HtmlElement {
	theElement := element.Div(formatSelect(selected)).Element()
	recipe.Part(theElement, partChannels)
	for _, group := range channelFields {
		groupElement := element.Div().Element()
		recipe.Part(groupElement, partChannelGroup)
		groupElement.AddAttribute("data-format", string(group.format))
		channelGroupBinding.Bind(groupElement)
		for _, field := range group.fields {
			groupElement.Children(field.render())
		}
		theElement.Children(groupElement)
	}
	return theElement
}

// render renders the labelled input for a channel.
func (field channelField) render() *element.HtmlElement {
	input := element.Input().Element()
	recipe.Part(input, partChannelInput)
	input.AddAttribute("data-channel", field.channel)
	input.Aria("label", field.label)
	if field.maximum == "" {
		input.AddAttribute("type", "text")
		input.AddAttribute("maxlength", "9")
		input.AddAttribute("spellcheck", "false")
	} else {
		input.AddAttribute("type", "number")
		input.AddAttribute("min", "0")
		input.AddAttribute("max", field.maximum)
		input.AddAttribute("inputmode", "numeric")
	}
	channelInputBinding.Bind(input)

	letter := element.Span(element.Text(field.letter)).Element()
	recipe.Part(letter, partChannelLabel)
	letter.Aria("hidden", "true")

	element := element.Span(letter).Element()
	element.ChangeTagName("label")
	element.Children(input)
	recipe.Part(element, partChannelField)
	element.AddAttribute("data-channel", field.channel)
	channelFieldBinding.Bind(element)
	return element
}

// formatSelect renders the choice of format.
func formatSelect(selected Format) *element.HtmlElement {
	theElement := element.Select().Element()
	recipe.Part(theElement, partFormatSelect)
	theElement.AriaTranslation("label", messages.Messages.ColourFormat())
	for _, format := range []Format{FormatHexadecimal, FormatRgb, FormatHsl} {
		option := element.Option(element.Text(formatNames[format])).Element()
		option.AddAttribute("value", string(format))
		if format == selected {
			option.AddAttributeBool("selected")
		}
		theElement.Children(option)
	}
	formatSelectBinding.Bind(theElement)
	return theElement
}
