package icons

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// inlineStylesheet moves the rules of the stylesheets inside an svg onto
// the elements they style, and removes the stylesheets. Eva Icons, and a
// few icons of other sets, style their shapes with a <style> of class
// rules such as .cls-1{fill:#fff;opacity:0}. Inline in a page, such a
// stylesheet is global: it restyles every element of the page with that
// class, including the shapes of other icons that give the class another
// meaning. Each element instead gets the declarations of its classes in its
// own style attribute, ahead of any it already has, so it looks the same
// and nothing outside the icon changes. An svg whose stylesheet holds
// anything but class rules is left as it is.
func inlineStylesheet(root *html.Node) {
	var stylesheets []*html.Node
	rules := map[string]string{}
	for node := range root.Descendants() {
		if node.Type != html.ElementNode || node.Data != "style" {
			continue
		}
		parsed, ok := classRules(textOf(node))
		if !ok {
			return
		}
		for class, declarations := range parsed {
			rules[class] += declarations
		}
		stylesheets = append(stylesheets, node)
	}
	if len(stylesheets) == 0 {
		return
	}
	for node := range root.Descendants() {
		if node.Type == html.ElementNode {
			applyClassRules(node, rules)
		}
	}
	for _, stylesheet := range stylesheets {
		parent := stylesheet.Parent
		parent.RemoveChild(stylesheet)
		if parent.Data == "defs" && isBlank(parent) {
			parent.Parent.RemoveChild(parent)
		}
	}
}

// classRule matches one rule of a stylesheet that selects a single class.
var classRule = regexp.MustCompile(`^\s*\.([A-Za-z_][\w-]*)\s*\{([^{}]*)\}`)

// classRules reads a stylesheet made only of single-class rules into each
// class's declarations, each ending in a semicolon. It reports false for a
// stylesheet with any other kind of rule.
func classRules(stylesheet string) (map[string]string, bool) {
	rules := map[string]string{}
	rest := stylesheet
	for strings.TrimSpace(rest) != "" {
		match := classRule.FindStringSubmatch(rest)
		if match == nil {
			return nil, false
		}
		for declaration := range strings.SplitSeq(match[2], ";") {
			if declaration = strings.TrimSpace(declaration); declaration != "" {
				rules[match[1]] += declaration + ";"
			}
		}
		rest = rest[len(match[0]):]
	}
	return rules, true
}

// applyClassRules writes the declarations of an element's classes into
// its style attribute, in the order of its classes, ahead of the style it
// already has, and drops the classes the rules cover.
func applyClassRules(node *html.Node, rules map[string]string) {
	classIndex := slices.IndexFunc(node.Attr, func(attribute html.Attribute) bool { return attribute.Key == "class" })
	if classIndex < 0 {
		return
	}
	var declarations string
	var kept []string
	for class := range strings.FieldsSeq(node.Attr[classIndex].Val) {
		if rule, found := rules[class]; found {
			declarations += rule
		} else {
			kept = append(kept, class)
		}
	}
	if declarations == "" {
		return
	}
	if len(kept) == 0 {
		node.Attr = slices.Delete(node.Attr, classIndex, classIndex+1)
	} else {
		node.Attr[classIndex].Val = strings.Join(kept, " ")
	}
	styleIndex := slices.IndexFunc(node.Attr, func(attribute html.Attribute) bool { return attribute.Key == "style" })
	if styleIndex < 0 {
		node.Attr = append(node.Attr, html.Attribute{Key: "style", Val: declarations})
		return
	}
	node.Attr[styleIndex].Val = declarations + node.Attr[styleIndex].Val
}

// textOf is the text inside a node.
func textOf(node *html.Node) string {
	var text strings.Builder
	for child := range node.Descendants() {
		if child.Type == html.TextNode {
			text.WriteString(child.Data)
		}
	}
	return text.String()
}

// isBlank reports whether a node holds nothing but whitespace.
func isBlank(node *html.Node) bool {
	for child := range node.ChildNodes() {
		if child.Type != html.TextNode || strings.TrimSpace(child.Data) != "" {
			return false
		}
	}
	return true
}
