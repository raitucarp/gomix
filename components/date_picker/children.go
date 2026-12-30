package datepicker

// removeChildren empties element, so a part can be rendered again.
func removeChildren(element *HtmlElement) {
	node := element.GetNode()
	for node.FirstChild != nil {
		node.RemoveChild(node.FirstChild)
	}
}
