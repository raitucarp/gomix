package site

import (
	"reflect"

	"golang.org/x/net/html"
)

// choiceMethods finds the methods that pick the values of one variant
// attribute when their names are not the ones methodName makes, such as
// AspectRatioSquare for "1/1" or Vertical for "vertical". Every method
// that takes nothing and returns the component is called on a fresh copy
// of it; it picks a value when it sets the attribute to that value and
// changes nothing else, so the playground, which only sets attributes,
// shows what the method does. The shortest name wins.
func choiceMethods(render func() IsComponent, attribute string) map[string]string {
	found := map[string]string{}
	subjectType := reflect.TypeOf(render())
	steady := render().Element().Render() == render().Element().Render()
	for index := 0; index < subjectType.NumMethod(); index++ {
		method := subjectType.Method(index)
		if method.Type.NumIn() != 1 || method.Type.NumOut() != 1 || method.Type.Out(0) != subjectType {
			continue
		}
		value, picked := pickedValue(render, method.Name, attribute, steady)
		if !picked {
			continue
		}
		if existing, taken := found[value]; !taken || len(method.Name) < len(existing) {
			found[value] = method.Name
		}
	}
	return found
}

// pickedValue calls one method on a fresh copy of the component and says
// which value of the attribute it picks. When renders of the component do
// not differ from each other (steady), the method must leave the markup
// as setting the attribute by hand does.
func pickedValue(render func() IsComponent, name string, attribute string, steady bool) (value string, picked bool) {
	defer func() {
		if recover() != nil {
			value, picked = "", false
		}
	}()
	before := render()
	original := before.Element().GetAttribute(attribute)
	called := reflect.ValueOf(render()).MethodByName(name).Call(nil)[0].Interface()
	after, isComponent := called.(IsComponent)
	if !isComponent {
		return "", false
	}
	value = after.Element().GetAttribute(attribute)
	if value == "" || value == original {
		return "", false
	}
	if steady {
		setCarriers(before.Element().GetNode(), attribute, value)
		if before.Element().Render() != after.Element().Render() {
			return "", false
		}
	}
	return value, true
}

// setCarriers sets an attribute on a component's root and on every part
// that carries it, as the playground script does.
func setCarriers(root *html.Node, attribute string, value string) {
	setAttribute(root, attribute, value)
	var visit func(node *html.Node)
	visit = func(node *html.Node) {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if hasAttribute(child, attribute) {
				setAttribute(child, attribute, value)
			}
			visit(child)
		}
	}
	visit(root)
}

func hasAttribute(node *html.Node, key string) bool {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return true
		}
	}
	return false
}

func setAttribute(node *html.Node, key string, value string) {
	for index, attribute := range node.Attr {
		if attribute.Key == key {
			node.Attr[index].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}
