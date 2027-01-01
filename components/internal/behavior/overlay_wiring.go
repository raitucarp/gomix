package behavior

import (
	"slices"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

// WiredPart is a part of a component instance found by EachPart, so the
// component can connect it to its other parts after they are composed:
// pointing a trigger at the dialog it opens, or labelling a dialog with
// its title.
type WiredPart struct {
	// Name is the part's name (its data-part).
	Name string
	// Index counts the parts of the same name before this one.
	Index int
	node  *html.Node
}

// EachPart calls visit, in document order, for every part of the
// component named scope (its data-scope) inside root, root excluded. It
// does not enter a nested instance of the same component, whose parts
// belong to that instance.
func EachPart(root *element.HtmlElement, scope string, visit func(part WiredPart)) {
	counts := map[string]int{}
	var walk func(node *html.Node)
	walk = func(node *html.Node) {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type != html.ElementNode {
				continue
			}
			if attributeOf(child, "data-scope") == scope {
				name := attributeOf(child, "data-part")
				if name == "root" {
					continue
				}
				visit(WiredPart{Name: name, Index: counts[name], node: child})
				counts[name]++
			}
			walk(child)
		}
	}
	walk(root.GetNode())
}

// SetAttribute sets an attribute of the part, replacing any value it had.
func (part WiredPart) SetAttribute(key string, value string) {
	index := slices.IndexFunc(part.node.Attr, func(attribute html.Attribute) bool { return attribute.Key == key })
	if index >= 0 {
		part.node.Attr[index].Val = value
		return
	}
	part.node.Attr = append(part.node.Attr, html.Attribute{Key: key, Val: value})
}

// Attribute returns the value of an attribute of the part, or "".
func (part WiredPart) Attribute(key string) string {
	return attributeOf(part.node, key)
}

// Invoke makes the part, a button, run command on the element whose id is
// target, as Invoke does.
func (part WiredPart) Invoke(target element.ElementIdentifier, command InvokerCommand) {
	part.SetAttribute("commandfor", string(target))
	part.SetAttribute("command", string(command))
}

func attributeOf(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}
