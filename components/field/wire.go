package field

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
	"strings"
)

// wire applies the field's ids and state to its parts and control. It runs
// after every option, so options can be given in any order.
func (field *RootComponent) wire() {
	var described []string
	if field.control != nil && field.control.describedBy != "" {
		described = append(described, field.control.describedBy)
	}
	for index, helper := range field.helpers {
		identifier := partIdentifier(field.identifier, "helper", index)
		helper.element.AddAttribute("id", identifier)
		described = append(described, identifier)
	}
	for index, errorText := range field.errors {
		identifier := partIdentifier(field.identifier, "error", index)
		errorText.element.AddAttribute("id", identifier)
		if field.state.invalid {
			errorText.element.RemoveAttribute("hidden")
			described = append(described, identifier)
		}
	}

	states := []*element.HtmlElement{field.element}
	for index, label := range field.labels {
		states = append(states, label.element)
		label.element.AddAttribute("id", partIdentifier(field.identifier, "label", index))
		if field.state.required {
			label.indicator.RemoveAttribute("hidden")
		}
	}
	for _, element := range states {
		markState(element, "data-invalid", field.state.invalid)
		markState(element, "data-required", field.state.required)
		markState(element, "data-disabled", field.state.disabled)
		markState(element, "data-readonly", field.state.readOnly)
	}

	if field.control != nil {
		field.wireControl(strings.Join(described, " "))
	}
}

// wireControl gives the control its id, name, description and state.
func (field *RootComponent) wireControl(describedBy string) {
	node := field.control.node
	native := isNativeControl(node)
	setAttribute(node, "id", field.identifier)
	for index, label := range field.labels {
		if native {
			label.element.AddAttribute("for", field.identifier)
		} else if index == 0 {
			setAttribute(node, "aria-labelledby", label.element.GetAttribute("id"))
		}
	}
	if describedBy != "" {
		setAttribute(node, "aria-describedby", describedBy)
	} else {
		removeAttribute(node, "aria-describedby")
	}

	if field.state.invalid {
		setAttribute(node, "aria-invalid", "true")
		setAttribute(node, "data-invalid", "")
	}
	if field.state.required {
		if native {
			setAttribute(node, "required", "")
		} else {
			setAttribute(node, "aria-required", "true")
		}
	}
	if field.state.disabled {
		setAttribute(node, "data-disabled", "")
		if native {
			setAttribute(node, "disabled", "")
		} else {
			setAttribute(node, "aria-disabled", "true")
		}
	}
	if field.state.readOnly {
		setAttribute(node, "data-readonly", "")
		switch {
		case takesReadOnly(node):
			setAttribute(node, "readonly", "")
		case isCheckable(node):
			setAttribute(node, behavior.CheckableReadOnlyAttribute, "")
			setAttribute(node, "aria-readonly", "true")
		default:
			setAttribute(node, "aria-readonly", "true")
		}
	}
	field.wireGroupMembers()
}

// markState sets or removes a boolean data attribute.
func markState(element *element.HtmlElement, key string, on bool) {
	if on {
		element.AddAttributeBool(key)
	} else {
		element.RemoveAttribute(key)
	}
}
