package drawer

// BackdropComponent dims the page behind the open drawer.
type BackdropComponent struct {
	element *HtmlElement
}

// DrawerBackdrop dims the page behind the drawer; it is the Backdrop
// part, named in full so that Backdrop stays the ::backdrop style
// variant inside this package. It is drawn by the dialog element's own
// ::backdrop, so pass it to Root next to the content. Without it the page
// stays visible behind the drawer.
func DrawerBackdrop() *BackdropComponent {
	element := Span().Element()
	recipe.Part(element, partBackdrop)
	element.Hidden()
	return &BackdropComponent{element: element}
}

// Element returns a hidden placeholder: Root draws the backdrop on the
// dialog element instead.
func (backdrop *BackdropComponent) Element() *HtmlElement { return backdrop.element }
