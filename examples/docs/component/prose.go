package component

func init() {
	Register(ComponentPage{
		Name:        "Prose",
		Summary:     "Styles rich content it does not build itself, such as an article rendered from Markdown.",
		AlsoKnownAs: []string{"Typography plugin", "Rich text", "Article body"},
		Examples: []Demonstration{
			Demonstrate("Article", proseArticle),
			Demonstrate("Lists, code and tables", proseReference),
			Demonstrate("Sizes", proseSizes),
		},
		Parts: []AnatomyPart{
			Anatomy("Prose", "div", "Holds the content and styles the plain HTML elements inside it."),
		},
		Accessibility: []string{
			"Prose only styles; the meaning comes from the HTML inside it, so keep headings in order and give images alternative text.",
			"Lengths are relative to the prose's text size, so the whole article grows with the reader's font settings.",
		},
	})
}

func proseArticle() IsComponent {
	return Prose(
		H1(Text("Rendering on the server")),
		P(
			Text("A gomix page is built as a tree of Go values and rendered to HTML in one pass. "),
			Text("The browser receives complete markup and the CSS it needs, so the first paint is the "),
			Strong(Text("finished page")),
			Text(", not a loading screen."),
		),
		H2(Text("Why it matters")),
		P(
			Text("Readers on slow networks see content sooner, search engines index it as it is, and "),
			A(Text("progressive enhancement")).Href("#enhancement"),
			Text(" adds behaviour only where a component needs it."),
		),
		HtmlBlockquote(P(Text("Ship HTML first; add JavaScript where it earns its place."))),
		H3(Text("What runs in the browser")),
		P(Text("Only the small scripts of the components on the page, bundled once and loaded after the content.")),
		Hr(),
		P(Text("Next: "), A(Text("static generation")).Href("#static"), Text(".")),
	)
}

func proseReference() IsComponent {
	return Prose(
		H2(Text("Installing")),
		Ol(
			Li(Text("Create a module with "), HtmlCode(Text("go mod init")), Text(".")),
			Li(Text("Add gomix with "), HtmlCode(Text("go get github.com/raitucarp/gomix")), Text(".")),
			Li(Text("Press "), HtmlKbd(Text("Ctrl")), Text(" + "), HtmlKbd(Text("C")), Text(" to stop the server.")),
		),
		Pre(HtmlCode(Text("func main() {\n\tServe(Page(H1(Text(\"Hello\"))))\n}"))),
		H2(Text("Options")),
		Ul(
			Li(Text("Serve: an HTTP server with live pages.")),
			Li(Text("Static: one HTML file per route, ready for any host.")),
		),
		Table(
			THead(Tr(Th(Text("Mode")), Th(Text("Output")), Th(Text("Needs a server")))),
			TBody(
				Tr(Td(Text("Serve")), Td(Text("Responses")), Td(Text("Yes"))),
				Tr(Td(Text("Static")), Td(Text("HTML files")), Td(Text("No"))),
			),
		),
	)
}

func proseSizes() IsComponent {
	sample := func(label string) []IsComponent {
		return []IsComponent{
			H3(Text(label)),
			P(Text("Everything inside scales with the prose's size: headings, spacing and code all follow.")),
		}
	}
	return Div(
		Prose(sample("Small")...).SizeSmall(),
		Prose(sample("Medium")...).SizeMedium(),
		Prose(sample("Large")...).SizeLarge(),
		Prose(sample("Extra large")...).SizeExtraLarge(),
	).Element().Style(CssGrid(), Gap(8))
}
