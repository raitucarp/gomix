package guide

func init() {
	Register(DocumentationPage{
		Section: Guides,
		Order:   1,
		Slug:    "elements",
		Title:   "Elements",
		Summary: "Build HTML from typed Go functions, one for each element.",
		Content: elements,
	})
}

func elements() IsComponent {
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

		Subheading("Sections and headings"),
		Paragraph("The sectioning elements give a page its outline, which assistive technology uses to move around it: Header, Nav, Main, Article, Section, Aside, Footer and Search, with Address for contact details. H1 to H6 are headings; HGroup keeps a heading with its subtitle."),
		Example("An article's outline", articleOutline),

		Subheading("Text"),
		Paragraph("Phrasing elements mark up words within a paragraph. Each carries meaning, not only a look: Strong is importance, Em is stress, Mark is relevance, Code and Kbd are code and keys, Abbr expands an abbreviation, Time and Data carry a value a machine can read."),
		Example("Phrasing elements", phrasingElements),
		Example("Edits, quotations and annotations", editsAndQuotes),

		Subheading("Lists and grouping"),
		Paragraph("Ul and Ol are lists, with Li items; Ol's Start and Reversed number them. Dl is a description list of terms (Dt) and details (Dd). Figure groups an image, a quotation or a code listing with its FigCaption. Pre keeps whitespace, Blockquote quotes a passage and Hr separates topics."),
		Example("Lists", lists),
		Example("Figures, quotations and preformatted text", groupingElements),

		Subheading("Forms"),
		Paragraph("Form controls are the most attribute-rich elements, and their attributes are where the types help most: an input's Type is an InputType, its AutoComplete an InputAutoCompleteValue, a form's Method a FormMethod. A Label names a control through For and the control's Id, so clicking the label focuses the control and screen readers announce it."),
		Paragraph("Set an input's Type first. Methods that apply to some types only, such as Checked for checkboxes and Max for numbers and dates, write nothing until the type allows them. The form below sends its values back to this page, which ignores them; a real app points Action at a route of its own."),
		Example("A sign-up form", signUpForm),
		Example("Choices and ranges", choicesAndRanges),
		Note("Known gaps: Form accepts only other forms as constructor children, so add controls with Children on its Element, as the examples do. Label, Legend, Meter and Progress take exactly one child. An input has Max but no Min, and its Step takes whole numbers only."),

		Subheading("Interactive elements"),
		Paragraph("Details and Summary make a disclosure that opens and closes with no script; a shared Name opens one at a time. Popover on any element, with PopoverTarget on a button, makes a popover the browser shows, places on top and dismisses. Template holds markup the browser parses but does not show, for a script to copy; the Alpine.js addon repeats one for each item of a list."),
		Example("Disclosure and popover", interactiveElements),

		Subheading("Media"),
		Paragraph("Img shows an image; give it Alt, and Width and Height so the page does not move while it loads. Picture offers the browser alternatives through Source elements, by media query or format. Video and Audio play media, with Track for captions. Iframe embeds a page; SrcDoc embeds an element tree as that page. Canvas is a surface for scripts to draw on, Map and Area turn regions of an image into links, and Object embeds other content."),
		Paragraph("A static build copies no image files, so the examples below carry their drawings in the address itself: each is an .svg file of this guide, embedded and turned into a data address."),
		Example("Images and figures", imagesAndFigures),
		Example("Video and an embedded document", videoAndFrame),
		Note("Known gap: Img takes one child, which an img cannot have and the constructor ignores; pass nil."),

		Subheading("Tables"),
		Paragraph("Tables are for data in rows and columns. Caption names the table; THead, TBody and TFoot group its rows; Th's Scope says whether a header cell heads a column or a row, which lets screen readers read each cell with its headers."),
		Example("A table of data", dataTable),

		Subheading("SVG"),
		Paragraph("SvgString turns SVG markup into an element. Keep the markup in an .svg file and embed it, as this guide does, rather than writing it in a Go string. The icons modules do the same for thousands of icons; prefer them for icons."),
		Example("An embedded SVG file", embeddedSvg),

		Subheading("The document and its head"),
		Paragraph("An app rarely builds Html, Head or Body itself: Web and PageAt write the document, its title, the theme and the CSS. The head elements (Title, Meta, HtmlLink, Script, HtmlStyle, Base) exist for the few pages that need one more, such as a script that only one page loads. Put it in the page's content, as the htmx and Google Fonts addon pages do."),
		CodeListing(elementsHeadSnippet),

		Subheading("Elements and components together"),
		Paragraph("Anything with an Element method can be a child, so components take elements as children and elements take components. Build the structure from components and fill it with elements, or the other way round."),
		Example("Elements inside a component", elementsInCard),

		Subheading("Rendering"),
		Paragraph("A page renders its tree once, when it is requested or generated. Render returns one element's HTML on its own, which is what tests compare against. Styled elements carry their styles in data-style attributes until a page turns them into CSS; the utility classes guide explains how."),
		Example("An element and the HTML it renders", renderedHtml),
		relatedLinks(
			relatedLink{"Utility classes: style any element", "/guides/styling"},
			relatedLink{"Writing your own component from elements", "/guides/your-own-component"},
			relatedLink{"Reference: the element package", "/reference/element"},
		),
	)
}
