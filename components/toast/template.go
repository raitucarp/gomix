package toast

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// template is the markup a toaster's script copies for each toast it
// creates: a toast holding every type's glyph, a title, a description, an
// action button and a close button. The script keeps the glyph of the
// toast's type, fills in the text and drops what the toast does not use.
func template() *element.HtmlElement {
	theElement := element.Div().Element()
	recipe.Part(theElement, ui.RootPart)
	theElement.Aria("atomic", "true")
	fill(theElement, types, options{Description: " ", Closable: true, Action: &action{}})
	return element.Template(theElement).Element()
}
