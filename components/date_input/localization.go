package dateinput

import (
	"encoding/json"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// dateInputLocalizer renders a segmented date input again in the language
// of the page: its segments in the order that language writes a date, the
// separator between them and the placeholders of empty segments.
const dateInputLocalizer element.Localizer = "date-input"

func init() {
	element.RegisterLocalizer(dateInputLocalizer, localize)
}

// localization is what a segmented date input is rendered again from.
type localization struct {
	Name           string        `json:"name"`
	Label          *savedWording `json:"label,omitempty"`
	Value          string        `json:"value,omitempty"`
	Min            string        `json:"min,omitempty"`
	Max            string        `json:"max,omitempty"`
	Order          Order         `json:"order,omitempty"`
	Separator      string        `json:"separator,omitempty"`
	Unsubmitted    bool          `json:"unsubmitted,omitempty"`
	AccessibleName *savedWording `json:"accessibleName,omitempty"`
	Disabled       bool          `json:"disabled,omitempty"`
	ReadOnly       bool          `json:"readOnly,omitempty"`
	Required       bool          `json:"required,omitempty"`
	Invalid        bool          `json:"invalid,omitempty"`
}

// shownLanguage is the language the input is rendered in: the page's,
// once known, else English.
func (input *RootComponent) shownLanguage() i18n.Language {
	if input.language == "" {
		return i18n.English
	}
	return input.language
}

// writtenDate is the order of the segments, the separator between them
// and the text after the last: those chosen, else those of the language
// the input is rendered in. A chosen order or separator drops the
// language's ending, which belongs to its own way of writing a date.
func (input *RootComponent) writtenDate() languageOrder {
	written := orderOf(input.shownLanguage())
	if input.order != "" {
		written.order = input.order
		written.ending = ""
	}
	if input.separator != "" {
		written.separator = input.separator
		written.ending = ""
	}
	return written
}

// followLanguage attaches the localizer to a segmented input, with what
// to render it from, until the page's language is known; the browser's
// own input follows the reader's settings and needs none.
func (input *RootComponent) followLanguage() {
	if !input.segmented || input.language != "" {
		dateInputLocalizer.Detach(input.element)
		return
	}
	state, _ := json.Marshal(localization{
		Name: input.name, Label: input.labelWording.saved(), Value: input.value, Min: input.min, Max: input.max,
		Order: input.order, Separator: input.separator, Unsubmitted: !input.submitted, AccessibleName: input.accessibleName.saved(),
		Disabled: input.disabled, ReadOnly: input.readOnly, Required: input.required, Invalid: input.invalid,
	})
	dateInputLocalizer.Attach(input.element, string(state))
}

// localize renders the input target in language: it builds the input
// again from state, in that language, and puts its parts under target,
// whose own attributes, such as its size, stay.
func localize(target *element.HtmlElement, language i18n.Language, state string) {
	var saved localization
	if err := json.Unmarshal([]byte(state), &saved); err != nil {
		return
	}
	input := Root(saved.Name)
	input.language = language
	input.value, input.min, input.max = saved.Value, saved.Min, saved.Max
	input.order, input.separator = saved.Order, saved.Separator
	input.segmented, input.submitted = true, !saved.Unsubmitted
	input.accessibleName = saved.AccessibleName.restored()
	input.disabled, input.readOnly, input.required, input.invalid = saved.Disabled, saved.ReadOnly, saved.Required, saved.Invalid
	if label := saved.Label.restored(); !label.empty() {
		input.labelWith(label)
	} else {
		input.update()
	}
	node := target.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
	built := input.element.GetNode()
	for built.FirstChild != nil {
		part := built.FirstChild
		built.RemoveChild(part)
		node.AppendChild(part)
	}
	input.element = target
	input.update()
}
