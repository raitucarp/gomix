package alert

import "embed"

//go:embed scripts
var scripts embed.FS

func init() {
	RegisterScripts("alert", scripts)
}

// closeAttribute marks the button that hides its alert; see
// scripts/gomixAlert.js.
const closeAttribute = "data-alert-close"

// Closable adds a close button at the alert's end that hides it. label
// names the button for assistive technology, e.g. "Dismiss".
func (alert *RootComponent) Closable(label string) *RootComponent {
	button := CloseButton().Label(label).Size(CloseButtonSizeSmall).Element()
	button.AddAttributeBool(closeAttribute)
	area := Div(button).Element()
	recipe.Part(area, partCloseArea)
	alert.element.Children(area)
	return alert
}
