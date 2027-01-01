package rating

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
)

// RootComponent is a rating: a radio group of stars.
type RootComponent struct {
	element   *element.HtmlElement
	count     int
	value     float64
	name      string
	label     string
	allowHalf bool
	disabled  bool
	readOnly  bool
	required  bool
}

// Root renders a rating of five stars, none chosen.
func Root() *RootComponent {
	rating := &RootComponent{element: element.Div().Element(), count: 5}
	recipe.Part(rating.element, ui.RootPart)
	rating.element.Role("radiogroup")
	ui.SetPalette(rating.element, ui.PaletteOrange)
	rating.render()
	return rating
}

// render (re)creates the stars from the options.
func (rating *RootComponent) render() {
	root := rating.element.GetNode()
	for child := root.FirstChild; child != nil; child = root.FirstChild {
		root.RemoveChild(child)
	}
	for star := 1; star <= rating.count; star++ {
		if rating.allowHalf {
			rating.element.Children(rating.item(float64(star)-0.5, startHalf), rating.item(float64(star), endHalf))
		} else {
			rating.element.Children(rating.item(float64(star), whole))
		}
	}
	if rating.readOnly && rating.name != "" && rating.value > 0 {
		// Disabled radios are not submitted, so a read-only rating sends
		// its score from a hidden field.
		hidden := element.Input().Type(element.HiddenInputType).Name(rating.name).Value(strconv.FormatFloat(rating.value, 'f', -1, 64)).Element()
		rating.element.Children(hidden)
	}
	if rating.label == "" {
		rating.element.AriaTranslation("label", messages.Messages.Rating())
	} else {
		rating.element.Aria("label", rating.label)
	}
}

// step is the smallest score: half a star or one star.
func (rating *RootComponent) step() float64 {
	if rating.allowHalf {
		return 0.5
	}
	return 1
}

// groupName is the name the radios share: the rating's name, or one
// derived from its options so that the stars still form one group.
func (rating *RootComponent) groupName() string {
	if rating.name != "" {
		return rating.name
	}
	hash := fnv.New32a()
	hash.Write([]byte(rating.label + "\x00" + strconv.Itoa(rating.count)))
	return "gomix-rating-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// Name names the rating in the submitted form.
func (rating *RootComponent) Name(name string) *RootComponent {
	rating.name = name
	rating.render()
	return rating
}

// Label names the rating for assistive technology, e.g. "Rate this
// recipe"; "Rating" by default.
func (rating *RootComponent) Label(label string) *RootComponent {
	rating.label = label
	rating.render()
	return rating
}

// Count sets the number of stars.
func (rating *RootComponent) Count(stars int) *RootComponent {
	rating.count = max(1, stars)
	rating.render()
	return rating
}

// DefaultValue chooses a score when the page loads; with AllowHalf it may
// end in .5.
func (rating *RootComponent) DefaultValue(score float64) *RootComponent {
	rating.value = score
	rating.render()
	return rating
}

// AllowHalf splits each star into two halves, so scores go up in halves.
func (rating *RootComponent) AllowHalf() *RootComponent {
	rating.allowHalf = true
	rating.render()
	return rating
}

// ReadOnly shows the score without letting it change.
func (rating *RootComponent) ReadOnly() *RootComponent {
	rating.readOnly = true
	rating.element.AddAttributeBool("data-readonly")
	rating.element.Aria("readonly", "true")
	rating.render()
	return rating
}

// Disabled disables the rating.
func (rating *RootComponent) Disabled() *RootComponent {
	rating.disabled = true
	rating.element.AddAttributeBool("data-disabled")
	rating.element.Aria("disabled", "true")
	rating.render()
	return rating
}

// Required requires a score before the form submits.
func (rating *RootComponent) Required() *RootComponent {
	rating.required = true
	rating.element.Aria("required", "true")
	rating.render()
	return rating
}

// Size sets the size of the stars.
func (rating *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(rating.element, ui.KeySize, string(size))
	return rating
}

// Palette sets the colour of the filled stars; orange by default.
func (rating *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(rating.element, palette)
	return rating
}

// Element returns the rating's element.
func (rating *RootComponent) Element() *element.HtmlElement { return rating.element }

// Component returns the rating for utility styles.
func (rating *RootComponent) Component() *components.Comp {
	return &components.Comp{El: rating.element}
}
