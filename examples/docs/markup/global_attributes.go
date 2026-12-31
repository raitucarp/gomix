package markup

import "strings"

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   12,
		Slug:    "global-attributes",
		Title:   "Global attributes",
		Summary: "The attributes every element takes, and the HtmlElement methods that write them.",
		Content: globalAttributesPage,
	})
}

func globalAttributesPage() IsComponent {
	reference := elementPackage()
	probed := probeBuilder(func() any { return Span().Element() }, nil)
	writers := map[string]probedMethod{}
	for _, method := range probed {
		for _, attribute := range method.Attributes {
			name, _, _ := strings.Cut(attribute, "=")
			if strings.HasPrefix(name, "aria-") {
				name = "aria-*"
			}
			if strings.HasPrefix(name, "data-") {
				name = "data-*"
			}
			writers[name] = method
		}
	}
	var blocks []IsElement
	for _, attribute := range globalAttributes {
		var facts [][]string
		example := ""
		if method, found := writers[attribute]; found {
			facts, example = methodFacts(reference, "HtmlElement", method), "HtmlElement."+method.Name
		}
		if attribute == "style" {
			facts = [][]string{{"Method", "Style(utilities ...ApplyProp), which writes classes, not this attribute"}}
		}
		blocks = append(blocks, attributeBlock(attribute, attributeDescriptions[attribute], facts, example)...)
	}
	return Content(append([]IsElement{
		Headline("Global attributes"),
		Lead("Every element takes these attributes. Their methods are on HtmlElement, which Element returns from any builder."),
		Paragraph("Call the element's own methods first and Element last, then the global ones: A(Text(\"Docs\")).Href(\"/docs\").Element().Id(\"docs-link\").Title(\"Read the docs\"). Style, for utility classes, is on HtmlElement too; the Styles section covers it."),
		Subheading("Every global attribute"),
	}, append(blocks,
		Subheading("Event handlers"),
		Paragraph("Event handler attributes such as onclick are global too. gomix leaves them out on purpose: behaviour goes in files, through the Alpine.js, htmx and hyperscript addons, never in a Go string."),
		RelatedLinks(
			RelatedLink{Title: "Every element", Path: "/elements/every-element"},
			RelatedLink{Title: "Styles: utilities for any element", Path: "/styles/"},
		),
	)...)...)
}
