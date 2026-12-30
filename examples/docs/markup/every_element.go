package markup

import "strings"

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   11,
		Slug:    "every-element",
		Title:   "Every element",
		Summary: "Every HTML element gomix has, what it is for and the attribute methods of its builder.",
		Content: everyElementPage,
	})
}

func everyElementPage() IsComponent {
	blocks := []IsElement{
		Headline("Every element"),
		Lead("Every HTML element of the element package, grouped by kind: the function that makes it, its tag, what it is for and the methods its builder has for the element's own attributes."),
		Paragraph("Every builder also has Element, which returns the HtmlElement beneath it with the global attributes (Id, Class, Title, Lang, Role, Hidden, TabIndex, Data and Aria), Children and Style. In a package that aliases the components too, an element whose name a component has takes the prefix Html, such as HtmlButton."),
	}
	documented, _ := Lookup("element")
	for _, group := range elementCatalogue {
		var rows [][]string
		for _, element := range group.Entries {
			tag := ""
			if element.Tag != "" {
				tag = "<" + element.Tag + ">"
			}
			rows = append(rows, []string{element.Function, tag, element.Description, strings.Join(attributeMethods(documented, element.Function), ", ")})
		}
		blocks = append(blocks,
			Subheading(group.Title),
			DataTable([]string{"Function", "Tag", "What it is", "Attribute methods"}, rows...),
			RelatedLinks(RelatedLink{Title: "Examples of " + strings.ToLower(group.Title), Path: group.Path}),
		)
	}
	return Content(blocks...)
}

// sharedMethods are the methods every builder has, which the table leaves
// out.
var sharedMethods = map[string]bool{"Children": true, "Component": true, "Element": true, "Render": true}

// attributeMethods are the methods of the builder a function returns, for
// the element's own attributes, as the reference lists them.
func attributeMethods(documented ReferencePackage, function string) []string {
	builder := builderOf(documented, function)
	if builder == "" || builder == "HtmlElement" {
		return nil
	}
	var methods []string
	for _, group := range documented.Groups {
		for _, item := range group.Items {
			name, isMethod := strings.CutPrefix(item.Name, builder+".")
			if item.Kind == DeclarationMethod && isMethod && !sharedMethods[name] {
				methods = append(methods, name)
			}
		}
	}
	return methods
}

// builderOf is the type a function returns, without its pointer: anchor
// for A, svg for SvgString, which also returns an error.
func builderOf(documented ReferencePackage, function string) string {
	for _, group := range documented.Groups {
		for _, item := range group.Items {
			if item.Kind != DeclarationFunction || item.Name != function {
				continue
			}
			_, results, _ := strings.Cut(item.Declaration, ") ")
			tokens := strings.Fields(strings.NewReplacer("(", " ", ")", " ", ",", " ").Replace(results))
			for _, token := range tokens {
				if strings.HasPrefix(token, "*") {
					return strings.TrimPrefix(token, "*")
				}
			}
			if len(tokens) > 0 {
				return tokens[len(tokens)-1]
			}
		}
	}
	return ""
}
