package rating

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// half says which half of a star an item is, when stars are split.
type half string

const (
	whole     half = ""
	startHalf half = "start"
	endHalf   half = "end"
)

// item renders the radio for one score: a label holding a visually hidden
// radio button and the star (or half star) it fills.
func (rating *RootComponent) item(score float64, part half) *element.HtmlElement {
	value := strconv.FormatFloat(score, 'f', -1, 64)
	radio := element.Input().Type(element.RadioInputType).Element()
	recipe.Part(radio, partInput)
	radio.AddAttribute("name", rating.groupName())
	radio.AddAttribute("value", value)
	radio.Aria("label", value+" "+stars(score))
	if score == rating.value {
		radio.AddAttributeBool("checked")
	}
	if rating.disabled || rating.readOnly {
		radio.AddAttributeBool("disabled")
	}
	if rating.required && score == rating.step() {
		radio.AddAttributeBool("required")
	}

	indicator := glyph.Render(ui.GlyphStar)
	recipe.Part(indicator, partIndicator)

	label := element.Label(radio).Element()
	label.Children(indicator)
	recipe.Part(label, partItem)
	label.AddAttribute("data-value", value)
	if part != whole {
		label.AddAttribute("data-half", string(part))
	}
	return label
}

// stars is the word for a number of stars.
func stars(score float64) string {
	if score == 1 {
		return "star"
	}
	return "stars"
}
