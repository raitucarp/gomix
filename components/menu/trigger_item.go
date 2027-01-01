package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// TriggerItemComponent is the item that opens a submenu.
type TriggerItemComponent struct {
	element *element.HtmlElement
}

// TriggerItem renders the item that opens a submenu, followed by a
// chevron. Use it in Submenu.
func TriggerItem(children ...components.IsComponent) *TriggerItemComponent {
	tag := newItem(partTriggerItem, element.AriaRoleMenuItem, "", children)
	tag.RemoveAttribute("data-value")
	tag.AriaHasPopupMenu()
	tag.AriaExpanded(false)
	chevron := glyph.Render(ui.GlyphChevronRight)
	chevron.Style(styles.MsAuto())
	tag.Children(chevron)
	return &TriggerItemComponent{element: tag}
}

// Disabled keeps the submenu from opening.
func (item *TriggerItemComponent) Disabled() *TriggerItemComponent {
	disable(item.element)
	return item
}

// Element returns the item's element.
func (item *TriggerItemComponent) Element() *element.HtmlElement { return item.element }
