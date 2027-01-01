package dialog

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a dialog: its triggers and its content.
type RootComponent struct {
	element    *element.HtmlElement
	identifier string
	content    *ContentComponent
	modal      behavior.ModalOptions
}

// Root renders a dialog. identifier is the id of its dialog element, and
// names its title and description; it must be unique on the page. parts
// are the triggers, the backdrop and the content, which must be among
// them.
func Root(identifier string, parts ...components.IsComponent) *RootComponent {
	dialog := &RootComponent{element: element.Div().Element(), identifier: identifier}
	recipe.Part(dialog.element, ui.RootPart)
	backdrop := false
	for _, part := range parts {
		switch part := part.(type) {
		case *ContentComponent:
			dialog.content = part
		case *BackdropComponent:
			backdrop = true
			continue
		}
		dialog.element.Children(part.Element())
	}
	if dialog.content != nil {
		if backdrop {
			dialog.content.element.AddAttributeBool("data-backdrop")
		}
		dialog.applyModal()
	}
	dialog.wire()
	return dialog
}

// wire connects the parts: triggers open the dialog element, close and
// action triggers close it, and the title and description label it.
func (dialog *RootComponent) wire() {
	titled, described := false, false
	behavior.EachPart(dialog.element, recipe.Name(), func(part behavior.WiredPart) {
		switch part.Name {
		case partTrigger:
			part.Invoke(element.ElementIdentifier(dialog.identifier), behavior.CommandShowModal)
			part.SetAttribute("aria-haspopup", "dialog")
			part.SetAttribute("aria-controls", dialog.identifier)
		case partCloseTrigger, partActionTrigger:
			part.Invoke(element.ElementIdentifier(dialog.identifier), behavior.CommandClose)
		case partTitle:
			if part.Index == 0 {
				part.SetAttribute("id", dialog.identifier+"-title")
				titled = true
			}
		case partDescription:
			if part.Index == 0 {
				part.SetAttribute("id", dialog.identifier+"-description")
				described = true
			}
		}
	})
	behavior.EachPart(dialog.element, recipe.Name(), func(part behavior.WiredPart) {
		if part.Name != partPositioner || part.Index > 0 {
			return
		}
		part.SetAttribute("id", dialog.identifier)
		if titled {
			part.SetAttribute("aria-labelledby", dialog.identifier+"-title")
		}
		if described {
			part.SetAttribute("aria-describedby", dialog.identifier+"-description")
		}
	})
}

// applyModal gives the dialog element the modal behaviour with the
// current options.
func (dialog *RootComponent) applyModal() {
	if dialog.content != nil {
		behavior.Modal(dialog.content.element, dialog.modal)
	}
}

// Size sets how wide the dialog is.
func (dialog *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(dialog.element, ui.KeySize, string(size))
	return dialog
}

// Placement sets where the dialog sits in the viewport.
func (dialog *RootComponent) Placement(placement Placement) *RootComponent {
	recipe.Set(dialog.element, keyPlacement, string(placement))
	return dialog
}

// ScrollBehavior sets what scrolls when the content is taller than the
// viewport. With ScrollBehaviorOutside the page behind may scroll too.
func (dialog *RootComponent) ScrollBehavior(behavior ScrollBehavior) *RootComponent {
	recipe.Set(dialog.element, keyScrollBehavior, string(behavior))
	dialog.modal.AllowScroll = behavior == ScrollBehaviorOutside
	dialog.applyModal()
	return dialog
}

// Palette sets the colours of the solid action and the focus rings.
func (dialog *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(dialog.element, palette)
	return dialog
}

// Alert makes the dialog an alert dialog: it interrupts the user with an
// urgent message that needs an answer. Assistive technology announces it
// as such, and clicking the backdrop does not dismiss it; Escape and the
// dialog's own buttons still close it.
func (dialog *RootComponent) Alert() *RootComponent {
	if dialog.content != nil {
		dialog.content.element.Role("alertdialog")
	}
	dialog.modal.NoLightDismiss = true
	dialog.applyModal()
	return dialog
}

// PreventLightDismiss keeps the dialog open when the user clicks the
// backdrop; Escape and the dialog's own buttons still close it.
func (dialog *RootComponent) PreventLightDismiss() *RootComponent {
	dialog.modal.NoLightDismiss = true
	dialog.applyModal()
	return dialog
}

// DefaultOpen opens the dialog as soon as the page loads.
func (dialog *RootComponent) DefaultOpen() *RootComponent {
	dialog.modal.DefaultOpen = true
	dialog.applyModal()
	return dialog
}

// Element returns the dialog's element.
func (dialog *RootComponent) Element() *element.HtmlElement { return dialog.element }

// Component returns the dialog for utility styles.
func (dialog *RootComponent) Component() *components.Comp {
	return &components.Comp{El: dialog.element}
}
