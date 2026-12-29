package box

// Tag is the HTML element a box renders as.
type Tag string

const (
	// Division renders a div, the default.
	Division Tag = "div"
	// Section renders a section: a thematic group of content.
	Section Tag = "section"
	// Article renders an article: self-contained content.
	Article Tag = "article"
	// Sidebar renders an aside: content beside the main content.
	Sidebar Tag = "aside"
	// Header renders a header.
	Header Tag = "header"
	// Footer renders a footer.
	Footer Tag = "footer"
	// Main renders main: the page's main content.
	Main Tag = "main"
	// Navigation renders nav: a block of navigation links.
	Navigation Tag = "nav"
	// Inline renders a span, for a box inside a line of text.
	Inline Tag = "span"
)
