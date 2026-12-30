package htmx

import "strings"

// Trigger sends the request on an event, instead of the element's default
// one: hx-trigger.
func (builder *htmx) Trigger(event Event) *htmx {
	return builder.TriggerWith(On(event))
}

// TriggerWith sends the request on each of the triggers, with their
// modifiers: hx-trigger. Calling it again adds more triggers.
func (builder *htmx) TriggerWith(triggers ...*TriggerSpecification) *htmx {
	for _, trigger := range triggers {
		builder.triggers = append(builder.triggers, trigger.String())
	}
	return builder.attribute("hx-trigger", strings.Join(builder.triggers, ", "))
}
