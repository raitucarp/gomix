package menu

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// CheckboxItemComponent is an item that turns an option on or off.
type CheckboxItemComponent struct {
	element *element.HtmlElement
}

// CheckboxItem renders an item that toggles an option, with a check when
// it is on. value names it in data-value. Choosing it keeps the menu open.
func CheckboxItem(value string, children ...components.IsComponent) *CheckboxItemComponent {
	element := newItem(partItem, "menuitemcheckbox", value, nil)
	element.Children(indicator(ui.GlyphCheck))
	appendChildren(element, children)
	element.Aria("checked", "false")
	return &CheckboxItemComponent{element: element}
}

// indicator renders the mark shown on a checked item.
func indicator(theGlyph ui.GlyphName) *element.HtmlElement {
	element := element.Span(glyph.Render(theGlyph)).Element()
	recipe.Part(element, partItemIndicator)
	return element
}

// Checked turns the option on when the page loads.
func (item *CheckboxItemComponent) Checked() *CheckboxItemComponent {
	item.element.Aria("checked", "true")
	return item
}

// Disabled keeps the item from being chosen or focused.
func (item *CheckboxItemComponent) Disabled() *CheckboxItemComponent {
	disable(item.element)
	return item
}

// Element returns the item's element.
func (item *CheckboxItemComponent) Element() *element.HtmlElement { return item.element }
