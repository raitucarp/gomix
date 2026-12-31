package components

import (
	"bytes"
	"iter"
	"regexp"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"golang.org/x/net/html"
)

type IsComponent interface {
	Element() *element.HtmlElement
	// Render() string
}

type Comp struct {
	El *element.HtmlElement

	// stylesheets []string
	// scripts     []string
}

func Component(c IsComponent) IsComponent {
	comp := &Comp{
		El: c.Element(),
	}

	return *comp
}

func cloneNode(n *html.Node) *html.Node {
	if n == nil {
		return nil
	}
	clone := &html.Node{
		Type:      n.Type,
		DataAtom:  n.DataAtom,
		Data:      n.Data,
		Namespace: n.Namespace,
		Attr:      append([]html.Attribute{}, n.Attr...),
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		childClone := cloneNode(c)
		clone.AppendChild(childClone)
	}
	return clone
}

func ApplyLayout(layout IsComponent, e IsComponent) IsComponent {

	buffer := bytes.Buffer{}
	html.Render(&buffer, cloneNode(layout.Element().GetNode()))

	node, _ := html.Parse(&buffer)
	r := cloneNode(e.Element().GetNode())

	for desc := range node.Descendants() {
		if desc.Type == html.ElementNode && desc.Data == "slot" {
			desc.Parent.InsertBefore(r, desc)
			desc.Parent.RemoveChild(desc)

		}
	}

	n := element.CreateElementByNode(node)

	return n
}

func (e *Comp) Children(components ...IsComponent) *Comp {
	for _, comp := range components {
		e.El.Children(comp.Element())
	}
	return e
}

func (e Comp) Element() *element.HtmlElement {
	return e.El
}

func (c *Comp) As(el element.IsElement) *Comp {
	c.El.As(el)
	return c
}

var styleAttrPattern = regexp.MustCompile(`data-style-`)

func ExtractCSS(c IsComponent) string {
	el := c.Element()
	props := []string{}

	for desc := range selfAndDescendants(el.GetNode()) {
		if desc.Type == html.ElementNode {
			for _, attr := range desc.Attr {
				if !styleAttrPattern.MatchString(attr.Key) {
					continue
				}
				props = append(props, strings.Split(attr.Val, ";")...)
			}
		}
	}

	slices.Sort(props)
	props = slices.Compact(props)

	variantClassMap := map[string][]string{}
	variantPropsMap := map[string]map[string]string{}
	// variantNames := []string{}
	// classNameProps := map[string]string{}
	for desc := range selfAndDescendants(el.GetNode()) {
		if desc.Type == html.ElementNode {
			classnameAttrIndex := slices.IndexFunc(desc.Attr, func(attr html.Attribute) bool { return attr.Key == "data-classname" })
			if classnameAttrIndex == -1 {
				continue
			}
			className := "." + desc.Attr[classnameAttrIndex].Val

			for _, attr := range desc.Attr {
				if !styleAttrPattern.MatchString(attr.Key) {
					continue
				}

				variantStyleName := strings.Join(strings.Split(attr.Key, "-")[2:], "-")

				if variantPropsMap[variantStyleName] == nil {
					variantPropsMap[variantStyleName] = make(map[string]string)
				}
				// Elements styled alike share a class: write its rule once.
				if _, written := variantPropsMap[variantStyleName][className]; written {
					continue
				}
				variantPropsMap[variantStyleName][className] = attr.Val
				variantClassMap[variantStyleName] = append(
					variantClassMap[variantStyleName], className,
				)
			}
		}
	}

	css := styles.ExtractCSSFromStyle(variantClassMap, variantPropsMap)

	applyUtilityClasses(el.GetNode())

	return strings.Join(css, "\n")
}

// UseUtilityClasses turns the utility styles of component's elements
// into classes, as rendering a page does, without writing their CSS. It is
// for markup written out before the page renders, such as a template's
// text, whose CSS the page writes from another copy of the same markup.
func UseUtilityClasses(component IsComponent) {
	applyUtilityClasses(component.Element().GetNode())
}

// applyUtilityClasses joins each element's utility class to its own
// classes and drops the attributes the utility styles were recorded in.
func applyUtilityClasses(root *html.Node) {
	for desc := range selfAndDescendants(root) {
		if desc.Type == html.ElementNode {
			newAttr := []html.Attribute{}
			// The element's own classes and its utility class are joined
			// whatever order their attributes come in: a page styler may
			// add a class after the utility class was recorded.
			ownClass, utilityClass := "", ""
			for _, attr := range desc.Attr {
				if attr.Key == "class" {
					ownClass = attr.Val
				}

				if attr.Key == "data-classname" {
					utilityClass = attr.Val
				}

				if !styleAttrPattern.MatchString(attr.Key) && attr.Key != "data-classname" {
					newAttr = append(newAttr, attr)
					continue
				}
			}
			className := strings.TrimSpace(ownClass + " " + utilityClass)

			classIndex := slices.IndexFunc(newAttr, func(a html.Attribute) bool { return a.Key == "class" })
			if classIndex > -1 {
				newAttr[classIndex].Val = className
			} else if className != "" {
				newAttr = append(newAttr, html.Attribute{Key: "class", Val: strings.TrimSpace(className)})
			}
			desc.Attr = newAttr
		}
	}
}

// selfAndDescendants yields n and then every node below it.
func selfAndDescendants(n *html.Node) iter.Seq[*html.Node] {
	return func(yield func(*html.Node) bool) {
		if !yield(n) {
			return
		}
		for d := range n.Descendants() {
			if !yield(d) {
				return
			}
		}
	}
}
