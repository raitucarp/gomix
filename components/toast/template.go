package toast

// template is the markup a toaster's script copies for each toast it
// creates: a toast holding every type's glyph, a title, a description, an
// action button and a close button. The script keeps the glyph of the
// toast's type, fills in the text and drops what the toast does not use.
func template() *HtmlElement {
	element := Div().Element()
	recipe.Part(element, RootPart)
	element.Aria("atomic", "true")
	fill(element, types, options{Description: " ", Closable: true, Action: &action{}})
	return Template(element).Element()
}
