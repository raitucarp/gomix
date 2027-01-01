package color_picker

import (
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// The channels a slider sets.
const (
	channelHue   = "hue"
	channelAlpha = "alpha"
)

// channelSlider renders the slider for the hue or the alpha: a track
// painted by the behaviour script, over a checkerboard for alpha, and a
// thumb that takes the keyboard.
func channelSlider(channel string, label string, maximum int) *element.HtmlElement {
	thumb := element.Div().Element()
	recipe.Part(thumb, partChannelThumb)
	thumb.AddAttribute("data-channel", channel)
	thumb.Role("slider")
	thumb.AddAttribute("tabindex", "0")
	thumb.Aria("label", label)
	thumb.Aria("valuemin", "0")
	thumb.Aria("valuemax", strconv.Itoa(maximum))
	channelThumbBinding.Bind(thumb)

	track := element.Div(thumb).Element()
	recipe.Part(track, partChannelTrack)
	track.AddAttribute("data-channel", channel)
	channelTrackBinding.Bind(track)

	element := element.Div(track).Element()
	recipe.Part(element, partChannelSlider)
	element.AddAttribute("data-channel", channel)
	channelSliderBinding.Bind(element)
	return element
}
