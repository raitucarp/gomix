package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   1,
		Slug:    "",
		Title:   "Elements",
		Summary: "Build HTML from typed Go functions, one for each element.",
		Content: overviewPage,
	})
}

func overviewPage() IsComponent {
	return Content(
		Headline("Elements"),
		Lead("Every HTML element is a Go function. It takes the element's children, its methods set the element's attributes, and the page renders the tree as HTML."),
		Paragraph("Components are built from elements, and an app uses elements directly wherever no component fits: the markup of a page, a form, a table of data, or a component of its own. Elements and components mix freely, so a page is one tree of both."),
		Subheading("Creating elements"),
		Paragraph("Call an element's function with its children. Text makes a text node, and the page escapes it, so text is always shown as text and never read as markup."),
		Example("Elements and text", firstElements),
		Subheading("Attributes are typed methods"),
		Paragraph("A constructor returns a builder for its element, with one method for each attribute that element has: Href and Target on a link, Type and Placeholder on an input, Src and Alt on an image. Every method returns the builder, so calls chain. An attribute that takes one of a fixed set of values takes a named type, so only those values compile: TargetBlank, Noopener, LoadingLazy, EmailInputType."),
		Paragraph("Element returns the element under any builder: an HtmlElement. It carries what every element shares: the global attributes (Id, Class, Title, Lang, Role, Hidden, TabIndex, Data and Aria), Children, Style for utility classes, and Render. Call it last, once the element's own attributes are set."),
		Example("Element attributes, then global attributes", linkAttributes),
		Paragraph("AddAttribute and AddAttributeBool write any attribute by name, for the few that have no method yet. Addons use them for the attributes their libraries read."),
		Subheading("Children"),
		Paragraph("Children are kept in the order given. Children on an HtmlElement appends more after the element is made, which suits content built in a loop."),
		Example("A list built from a slice", listFromSlice),
		Subheading("Names shared with components"),
		Paragraph("A package that aliases the components as well as the elements has two candidates for some names: Button is both an element and a component. The component keeps the short name, and the element gets the prefix Html. This site's packages alias both, so its examples write HtmlButton for the plain button element."),
		elementsSharingNames(),
		Subheading("Elements and components together"),
		Paragraph("Anything with an Element method can be a child, so components take elements as children and elements take components. Build the structure from components and fill it with elements, or the other way round."),
		Example("Elements inside a component", elementsInCard),
		Subheading("Rendering"),
		Paragraph("A page renders its tree once, when it is requested or generated. Render returns one element's HTML on its own, which is what tests compare against. Styled elements carry their styles in data-style attributes until a page turns them into CSS; the Styles section explains how."),
		Example("An element and the HTML it renders", renderedHtml),
		Subheading("Every kind of element"),
		Paragraph("Each kind of element has a page of its own, with live examples and the code that made them."),
		elementPages(),
		RelatedLinks(
			RelatedLink{Title: "Styles: utilities for any element", Path: "/styles/"},
			RelatedLink{Title: "Writing your own component from elements", Path: "/guides/your-own-component"},
			RelatedLink{Title: "Reference: the element package", Path: "/reference/element"},
		),
	)
}
