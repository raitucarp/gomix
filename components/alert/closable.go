package alert

import (
	"embed"
	"github.com/raitucarp/gomix/components/close_button"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/element"
)

//go:embed scripts
var scripts embed.FS

func init() {
	behavior.RegisterScripts("alert", scripts)
}

// closeAttribute marks the button that hides its alert; see
// scripts/gomixAlert.js.
const closeAttribute = "data-alert-close"

// Closable adds a close button at the alert's end that hides it. label
// names the button for assistive technology, e.g. "Dismiss".
func (alert *RootComponent) Closable(label string) *RootComponent {
	button := close_button.Root().Label(label).Size(close_button.SizeSmall).Element()
	button.AddAttributeBool(closeAttribute)
	area := element.Div(button).Element()
	recipe.Part(area, partCloseArea)
	alert.element.Children(area)
	return alert
}
