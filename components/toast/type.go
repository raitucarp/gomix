package toast

import (
	"github.com/raitucarp/gomix/components/spinner"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// Type is what a toast reports. It sets the toast's glyph, its colour
// and how urgently it is announced.
type Type string

const (
	// TypeInfo is neutral information; it is the default.
	TypeInfo Type = "info"
	// TypeSuccess reports something that went well.
	TypeSuccess Type = "success"
	// TypeWarning asks for attention.
	TypeWarning Type = "warning"
	// TypeError reports a failure; it is announced at once.
	TypeError Type = "error"
	// TypeLoading shows work in progress, with a spinner; it stays until
	// closed or replaced.
	TypeLoading Type = "loading"
)

// types lists every type, in the order a toaster's template holds their
// glyphs.
var types = []Type{TypeInfo, TypeSuccess, TypeWarning, TypeError, TypeLoading}

// role is how urgently a toast of the type is announced.
func (toastType Type) role() element.AriaRole {
	if toastType == TypeError {
		return element.AriaRoleAlert
	}
	return element.AriaRoleStatus
}

// indicator draws the type's glyph, marked with the type.
func (toastType Type) indicator() *element.HtmlElement {
	var icon *element.HtmlElement
	switch toastType {
	case TypeSuccess:
		icon = ui.RenderGlyph(ui.GlyphSuccess)
	case TypeWarning:
		icon = ui.RenderGlyph(ui.GlyphWarning)
	case TypeError:
		icon = ui.RenderGlyph(ui.GlyphError)
	case TypeLoading:
		icon = spinner.Root().Size(spinner.SizeInherit).Element()
		icon.RemoveAttribute("role")
		icon.RemoveAttribute("aria-label")
	default:
		icon = ui.RenderGlyph(ui.GlyphInfo)
	}
	wrapper := element.Span(icon).Element()
	wrapper.AddAttribute(typeAttribute, string(toastType))
	return wrapper
}
