package field

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// labelableElements are the native controls a label element can point at
// with its for attribute.
var labelableElements = []string{"input", "select", "textarea", "button", "meter", "progress", "output"}

// widgetRoles are the roles of controls drawn without a native element,
// which are named with aria-labelledby instead.
var widgetRoles = []string{
	"textbox", "searchbox", "combobox", "listbox", "slider", "spinbutton",
	"switch", "checkbox", "radiogroup", "group", "tree", "grid",
}

// textEntryTypes are the input types that honour the readonly attribute.
var textEntryTypes = []string{
	"", "text", "email", "password", "search", "tel", "url", "number",
	"date", "datetime-local", "month", "time", "week",
}

// control is the element a field labels and describes.
type control struct {
	node *html.Node
	// describedBy is the control's own aria-describedby, kept in front of
	// the field's texts.
	describedBy string
}

// findControl returns the first control in document order at or below
// node: a visible native control or an element with a widget role.
func findControl(node *html.Node) *html.Node {
	if node.Type == html.ElementNode {
		if hasAttribute(node, "hidden") || attribute(node, "aria-hidden") == "true" {
			return nil
		}
		if isNativeControl(node) || slices.Contains(widgetRoles, attribute(node, "role")) {
			return node
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if found := findControl(child); found != nil {
			return found
		}
	}
	return nil
}

// isNativeControl reports whether node is a native control a label can
// point at.
func isNativeControl(node *html.Node) bool {
	if !slices.Contains(labelableElements, node.Data) {
		return false
	}
	return node.Data != "input" || attribute(node, "type") != "hidden"
}

// isCheckable reports whether node is a checkbox or radio input.
func isCheckable(node *html.Node) bool {
	kind := attribute(node, "type")
	return node.Data == "input" && (kind == "checkbox" || kind == "radio")
}

// takesReadOnly reports whether node honours the readonly attribute.
func takesReadOnly(node *html.Node) bool {
	return node.Data == "textarea" || node.Data == "input" && slices.Contains(textEntryTypes, strings.ToLower(attribute(node, "type")))
}

func attribute(node *html.Node, key string) string {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val
		}
	}
	return ""
}

func hasAttribute(node *html.Node, key string) bool {
	return slices.ContainsFunc(node.Attr, func(attribute html.Attribute) bool { return attribute.Key == key })
}

func setAttribute(node *html.Node, key string, value string) {
	for index := range node.Attr {
		if node.Attr[index].Key == key {
			node.Attr[index].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}

func removeAttribute(node *html.Node, key string) {
	node.Attr = slices.DeleteFunc(node.Attr, func(attribute html.Attribute) bool { return attribute.Key == key })
}
