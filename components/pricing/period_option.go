package pricing

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// PeriodOptionComponent is one choice of the period switch.
type PeriodOptionComponent struct {
	period Period
	label  components.IsComponent
}

// PeriodOption is one choice of the period switch: the period, and its
// label, such as "Yearly, two months free".
func PeriodOption(period Period, label components.IsComponent) *PeriodOptionComponent {
	return &PeriodOptionComponent{period: period, label: label}
}

// render writes the option as a radio button of the group name inside
// its label, chosen when checked is true.
func (option *PeriodOptionComponent) render(name string, checked bool) *element.HtmlElement {
	input := element.Input().Type(element.RadioInputType).Name(name).Value(string(option.period))
	if checked {
		input.Checked()
	}
	recipe.Part(input.Element(), partOptionInput)
	label := element.Label(input, option.label.Element()).Element()
	recipe.Part(label, partOption)
	return label
}
