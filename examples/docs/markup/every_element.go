package markup

import "strings"

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   11,
		Slug:    "every-element",
		Title:   "Every element",
		Summary: "Every HTML element gomix has, by kind, each linked to its own page.",
		Content: everyElementPage,
	})
}

func everyElementPage() IsComponent {
	blocks := []IsElement{
		Headline("Every element"),
		Lead("Every HTML element of the element package, grouped by kind. Each has a page of its own with every attribute the HTML standard gives it and the method that writes each one."),
		Paragraph("In a package that aliases the components too, an element whose name a component has takes the prefix Html, such as HtmlButton. Every element also takes the global attributes."),
		RelatedLinks(RelatedLink{Title: "The global attributes", Path: "/elements/global-attributes"}),
	}
	for _, group := range elementCatalogue {
		blocks = append(blocks,
			Subheading(group.Group.Title),
			elementCards(group.Entries),
			RelatedLinks(RelatedLink{Title: "Examples of " + strings.ToLower(group.Group.Title.String()), Path: group.Path}),
		)
	}
	return Content(blocks...)
}

// builderOf is the type a function returns, without its pointer: anchor
// for A, svg for SvgString, which also returns an error.
func builderOf(documented ReferencePackage, function string) string {
	for _, item := range documented.Items() {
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
	return ""
}
