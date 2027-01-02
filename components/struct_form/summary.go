package struct_form

import (
	"reflect"
	"time"

	"github.com/raitucarp/gomix/components"
	formatdate "github.com/raitucarp/gomix/components/format_date"
	formatnumber "github.com/raitucarp/gomix/components/format_number"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

// Summary renders the answers as a list of labels and values, for a
// review before the form is sent. It lists the fields the form shows:
// with Show, only those. Dates and numbers are written for the page's
// language, choices by their labels, and empty answers as not provided.
func (structForm *Form[Value]) Summary() *element.HtmlElement {
	list := element.Div().Element()
	list.ChangeTagName("dl")
	recipe.Part(list, partSummary)
	root := reflect.ValueOf(structForm.value).Elem()
	for _, described := range structForm.fields {
		if structForm.isHidden(described) {
			continue
		}
		term := element.Div(structForm.label(described)).Element()
		term.ChangeTagName("dt")
		recipe.Part(term, partTerm)
		detail := element.Div(structForm.answer(described, root.FieldByIndex(described.index))).Element()
		detail.ChangeTagName("dd")
		recipe.Part(detail, partDetail)
		entry := element.Div(term, detail).Element()
		recipe.Part(entry, partEntry)
		list.Children(entry)
	}
	return list
}

// answer writes a field's value for a reader.
func (structForm *Form[Value]) answer(described Field, value reflect.Value) components.IsComponent {
	if described.Control == ControlCheckbox && value.Kind() == reflect.Bool {
		if value.Bool() {
			return element.Translation(messages.Messages.Yes())
		}
		return element.Translation(messages.Messages.No())
	}
	text := format(described, value)
	if text == "" {
		return element.Translation(messages.Messages.NotProvided())
	}
	if described.isTime && described.Control == ControlDate {
		return formatdate.Root(value.Interface().(time.Time))
	}
	if described.Control == ControlNumber {
		switch {
		case value.CanInt():
			return formatnumber.Root(float64(value.Int()))
		case value.CanUint():
			return formatnumber.Root(float64(value.Uint()))
		case value.CanFloat():
			return formatnumber.Root(value.Float())
		}
	}
	if described.Control == ControlPassword {
		return element.Text("••••••••")
	}
	if choices, translated := structForm.choices[described.Name]; translated {
		for _, choice := range choices {
			if choice.value == text {
				return choice.label()
			}
		}
	}
	return element.Text(text)
}
