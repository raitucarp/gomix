package datepicker

import "github.com/raitucarp/gomix/element"

// removeChildren empties element, so a part can be rendered again.
func removeChildren(element *element.HtmlElement) {
	node := element.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
}
