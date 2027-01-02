package struct_form

import (
	"reflect"
	"slices"
	"strconv"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/checkbox"
	"github.com/raitucarp/gomix/components/field"
	"github.com/raitucarp/gomix/components/form"
	"github.com/raitucarp/gomix/components/input"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/native_select"
	"github.com/raitucarp/gomix/components/textarea"
	"github.com/raitucarp/gomix/element"
)

// Render renders the whole form: its fields, the hidden fields, and a
// submit button.
func (structForm *Form[Value]) Render() *form.RootComponent {
	submit := structForm.submit
	if submit == nil {
		submit = element.Translation(messages.Messages.Submit())
	}
	actions := Actions(button.Root(submit).Type(button.TypeSubmit))

	return structForm.Wrap(structForm.Fields(), actions)
}

// Wrap renders the form's own form element, with its name, action and
// method, around children: the fields and buttons of a layout of the
// app's own, such as one step of several.
func (structForm *Form[Value]) Wrap(children ...components.IsComponent) *form.RootComponent {
	rendered := form.Root(children...).Method(structForm.method).Name(structForm.name)
	if structForm.action != "" {
		rendered.Action(structForm.action)
	}
	if structForm.noValidate {
		rendered.NoValidate()
	}
	return rendered
}

// Actions renders a row for the form's buttons.
func Actions(buttons ...components.IsComponent) *element.HtmlElement {
	row := element.Div().Element()
	recipe.Part(row, partActions)
	for _, button := range buttons {
		row.Children(button.Element())
	}
	return row
}

// Fields renders the fields alone, with the hidden fields, to place in a
// form of the app's own, such as one with more buttons.
func (structForm *Form[Value]) Fields() *element.HtmlElement {
	container := element.Div().Element()
	recipe.Part(container, partFields)
	root := reflect.ValueOf(structForm.value).Elem()
	for _, described := range structForm.fields {
		value := root.FieldByIndex(described.index)
		if structForm.isHidden(described) {
			container.Children(hiddenInput(described, value))
			continue
		}
		container.Children(structForm.renderField(described, value).Element())
	}
	return container
}

// HiddenFields renders every field as a hidden input, to carry the
// answers through a page that does not show them, such as a review.
func (structForm *Form[Value]) HiddenFields() *element.HtmlElement {
	container := element.Div().Element()
	recipe.Part(container, partFields)
	root := reflect.ValueOf(structForm.value).Elem()
	for _, described := range structForm.fields {
		container.Children(hiddenInput(described, root.FieldByIndex(described.index)))
	}
	return container
}

// hiddenInput sends a field's value without showing it.
func hiddenInput(described Field, value reflect.Value) *element.HtmlElement {
	return element.Input().Type(element.HiddenInputType).Name(described.Name).Value(format(described, value)).Element()
}

// isHidden reports whether a field is sent as a hidden input.
func (structForm *Form[Value]) isHidden(described Field) bool {
	if slices.Contains(structForm.hiddenNames, described.Name) {
		return true
	}
	return len(structForm.shownNames) > 0 && !slices.Contains(structForm.shownNames, described.Name)
}

// renderField renders one field: its label, control, hint and error.
func (structForm *Form[Value]) renderField(described Field, value reflect.Value) *field.RootComponent {
	var children []components.IsComponent
	if described.Control != ControlCheckbox {
		children = append(children, field.Label(structForm.label(described)))
	}
	children = append(children, structForm.control(described, value))
	if hint := structForm.hint(described); hint != nil {
		children = append(children, field.HelperText(hint))
	}
	failure, failed := structForm.errors[described.Name]
	if failed {
		children = append(children, field.ErrorText(element.Translation(failure)))
	}

	rendered := field.Root(children...).Id(element.ElementIdentifier(structForm.name + "-" + described.Name))
	if described.Required {
		rendered.Required()
	}
	if failed {
		rendered.Invalid()
	}
	return rendered
}

// label is a field's label: its phrase, or its label tag.
func (structForm *Form[Value]) label(described Field) components.IsComponent {
	if phrase, translated := structForm.labels[described.Name]; translated {
		return element.Translation(phrase)
	}
	return element.Text(described.label)
}

// hint is a field's hint, or nil when it has none.
func (structForm *Form[Value]) hint(described Field) components.IsComponent {
	if phrase, translated := structForm.hints[described.Name]; translated {
		return element.Translation(phrase)
	}
	if described.hint != "" {
		return element.Text(described.hint)
	}
	return nil
}

// control renders the control a field is entered with, holding its value
// and its checks.
func (structForm *Form[Value]) control(described Field, value reflect.Value) components.IsComponent {
	text := format(described, value)
	switch described.Control {
	case ControlCheckbox:
		box := checkbox.Root(structForm.label(described)).Name(described.Name).Value(strconv.FormatBool(true))
		if value.Kind() == reflect.Bool && value.Bool() {
			box.Checked()
		}
		if described.Required {
			box.Required()
		}
		return box
	case ControlTextarea:
		area := textarea.Root().Name(described.Name).Value(text)
		if described.placeholder != "" {
			area.Placeholder(described.placeholder)
		}
		if described.MaximumLength > 0 {
			area.MaxLength(described.MaximumLength)
		}
		if described.MinimumLength > 0 {
			area.Element().AddAttribute("minlength", strconv.Itoa(described.MinimumLength))
		}
		if described.Required {
			area.Required()
		}
		return area
	case ControlSelect:
		return structForm.selection(described, text)
	}

	entry := input.Root().Type(input.Type(described.Control)).Name(described.Name).Value(text)
	if described.placeholder != "" {
		entry.Placeholder(described.placeholder)
	}
	if described.MaximumLength > 0 {
		entry.MaxLength(described.MaximumLength)
	}
	if described.Pattern != "" {
		entry.Pattern(described.Pattern)
	}
	if described.Required {
		entry.Required()
	}
	attributes := entry.Element()
	if described.MinimumLength > 0 {
		attributes.AddAttribute("minlength", strconv.Itoa(described.MinimumLength))
	}
	if described.Minimum != "" {
		attributes.AddAttribute("min", described.Minimum)
	}
	if described.Maximum != "" {
		attributes.AddAttribute("max", described.Maximum)
	}
	if described.kind == reflect.Float32 || described.kind == reflect.Float64 {
		attributes.AddAttribute("step", "any")
	}
	return entry
}

// selection renders a select of a field's choices, the current value
// chosen.
func (structForm *Form[Value]) selection(described Field, current string) components.IsComponent {
	var options []components.IsComponent
	if choices, translated := structForm.choices[described.Name]; translated {
		for _, choice := range choices {
			options = append(options, native_select.Option(choice.value, choice.label()))
		}
	} else {
		for _, option := range described.Options {
			options = append(options, native_select.Option(option, element.Text(option)))
		}
	}
	selection := native_select.Root(options...).Name(described.Name)
	if described.placeholder != "" {
		selection.Placeholder(described.placeholder)
	}
	if current != "" {
		selection.DefaultValue(current)
	}
	if described.Required {
		selection.Required()
	}
	return selection
}
