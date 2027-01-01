package markup

// catalogueEntry is one element: the function that makes it, its tag and
// what it is for.
type catalogueEntry struct {
	Function    string
	Tag         string
	Description string
}

// catalogueGroup is a kind of element and the elements of that kind.
type catalogueGroup struct {
	Group   *PageGroup
	Path    string
	Entries []catalogueEntry
}

// entry describes one element.
func entry(function string, tag string, description string) catalogueEntry {
	return catalogueEntry{Function: function, Tag: tag, Description: description}
}

// elementCatalogue is every element of the element package, by kind. Its
// test checks each function against the package's reference, so a renamed
// or missing element fails the build.
var elementCatalogue = []catalogueGroup{
	{Group: SectionsAndHeadingsGroup, Path: "/elements/sections", Entries: []catalogueEntry{
		entry("Header", "header", "Introductory content of a page or a section: a logo, a title, navigation."),
		entry("Nav", "nav", "A block of navigation links."),
		entry("Main", "main", "The main content of the page; one per page."),
		entry("Article", "article", "A self-contained piece that makes sense on its own: a post, a comment, a card."),
		entry("Section", "section", "A thematic part of a page, usually with a heading."),
		entry("Aside", "aside", "Content beside the main content: a sidebar, a note, related links."),
		entry("Footer", "footer", "The end of a page or a section: authorship, copyright, links."),
		entry("Search", "search", "A search or filtering form, as a landmark."),
		entry("Address", "address", "Contact details for the nearest article or the page."),
		entry("H1", "h1", "The page's main heading."),
		entry("H2", "h2", "A second-level heading."),
		entry("H3", "h3", "A third-level heading."),
		entry("H4", "h4", "A fourth-level heading."),
		entry("H5", "h5", "A fifth-level heading."),
		entry("H6", "h6", "A sixth-level heading."),
		entry("HGroup", "hgroup", "A heading together with its subtitle or tagline."),
		entry("Div", "div", "A container with no meaning of its own, for layout and styling."),
	}},
	{Group: TextGroup, Path: "/elements/phrasing", Entries: []catalogueEntry{
		entry("P", "p", "A paragraph."),
		entry("Span", "span", "A run of text with no meaning of its own, for styling."),
		entry("A", "a", "A link to another page, a place on this one, or a file."),
		entry("Strong", "strong", "Text of strong importance, seriousness or urgency."),
		entry("Em", "em", "Stressed emphasis that changes the meaning of a sentence."),
		entry("B", "b", "Text drawn to attention without extra importance, such as keywords."),
		entry("I", "i", "Text in an alternate voice: a term, a thought, a foreign phrase."),
		entry("U", "u", "Text with a non-textual annotation, such as a spelling mistake."),
		entry("S", "s", "Text that is no longer accurate or relevant."),
		entry("Small", "small", "Side comments and small print."),
		entry("Mark", "mark", "Text highlighted for its relevance, such as search matches."),
		entry("Code", "code", "A fragment of computer code."),
		entry("Kbd", "kbd", "Keyboard input or a key to press."),
		entry("Samp", "samp", "Sample output of a program."),
		entry("Var", "var", "A variable in a mathematical expression or in code."),
		entry("Abbr", "abbr", "An abbreviation, with its expansion in Title."),
		entry("Dfn", "dfn", "The term a sentence defines."),
		entry("Cite", "cite", "The title of a creative work."),
		entry("Q", "q", "A short inline quotation."),
		entry("Time", "time", "A date or a time, with a value machines can read."),
		entry("Data", "data", "Content with a value machines can read, such as a product code."),
		entry("Sub", "sub", "Subscript text."),
		entry("Sup", "sup", "Superscript text."),
		entry("Ins", "ins", "Text added to the document."),
		entry("Del", "del", "Text removed from the document."),
		entry("Bdi", "bdi", "Text isolated from the direction of the text around it."),
		entry("Bdo", "bdo", "Text in a direction set explicitly."),
		entry("Ruby", "ruby", "A ruby annotation, for pronunciation of East Asian characters."),
		entry("Rt", "rt", "The text of a ruby annotation."),
		entry("Rp", "rp", "Parentheses shown where ruby annotations are not supported."),
		entry("Br", "br", "A line break inside text, such as in a poem or an address."),
		entry("Wbr", "wbr", "A place where a long word may break."),
		entry("Text", "", "A text node; the page escapes it, so it is never read as markup."),
	}},
	{Group: ListsAndGroupingGroup, Path: "/elements/lists", Entries: []catalogueEntry{
		entry("Ul", "ul", "A list whose order does not matter."),
		entry("Ol", "ol", "A numbered list whose order matters."),
		entry("Li", "li", "An item of a list or a menu."),
		entry("Menu", "menu", "A list of commands, such as a toolbar."),
		entry("Dl", "dl", "A description list of terms and their details."),
		entry("Dt", "dt", "A term of a description list."),
		entry("Dd", "dd", "The details of a term."),
		entry("Figure", "figure", "Self-contained content such as an image or a listing, with its caption."),
		entry("FigCaption", "figcaption", "The caption of a figure."),
		entry("Blockquote", "blockquote", "A passage quoted from another source."),
		entry("Pre", "pre", "Preformatted text whose whitespace is kept."),
		entry("Hr", "hr", "A break between topics."),
	}},
	{Group: FormsGroup, Path: "/elements/forms", Entries: []catalogueEntry{
		entry("Form", "form", "A form that sends what the reader enters."),
		entry("Input", "input", "A control for typing or choosing a value; its type says which."),
		entry("TextArea", "textarea", "A control for several lines of text."),
		entry("Select", "select", "A control for choosing from a list of options."),
		entry("Option", "option", "One option of a select or a data list."),
		entry("OptGroup", "optgroup", "A labelled group of options."),
		entry("DataList", "datalist", "Suggested values for an input."),
		entry("Button", "button", "A button that submits, resets or does what a script says."),
		entry("Label", "label", "The name of a control; clicking it focuses the control."),
		entry("FieldSet", "fieldset", "A group of related controls."),
		entry("Legend", "legend", "The caption of a field set."),
		entry("Output", "output", "The result of a calculation or an action."),
		entry("Meter", "meter", "A value within a known range, such as disk usage."),
		entry("Progress", "progress", "How far a task has got."),
	}},
	{Group: InteractiveElementsGroup, Path: "/elements/interactive", Entries: []catalogueEntry{
		entry("Details", "details", "A disclosure that opens and closes with no script."),
		entry("Summary", "summary", "The always-visible label of a disclosure."),
		entry("Dialog", "dialog", "A dialog box or a modal window."),
		entry("Template", "template", "Markup the browser parses but does not show, for scripts to copy."),
	}},
	{Group: MediaGroup, Path: "/elements/media", Entries: []catalogueEntry{
		entry("Img", "img", "An image."),
		entry("Picture", "picture", "An image with alternative sources by media query or format."),
		entry("Source", "source", "One alternative source of a picture, a video or an audio."),
		entry("Video", "video", "A video player."),
		entry("Audio", "audio", "An audio player."),
		entry("Track", "track", "Captions or subtitles for a video or an audio."),
		entry("Iframe", "iframe", "Another page embedded in this one."),
		entry("Object", "object", "An external resource embedded in the page."),
		entry("Param", "param", "A parameter of an object."),
		entry("Canvas", "canvas", "A surface scripts draw on."),
		entry("Map", "map", "An image map: clickable regions of an image."),
		entry("Area", "area", "One clickable region of an image map."),
	}},
	{Group: TablesGroup, Path: "/elements/tables", Entries: []catalogueEntry{
		entry("Table", "table", "Data in rows and columns."),
		entry("Caption", "caption", "The title of a table."),
		entry("THead", "thead", "The header rows of a table."),
		entry("TBody", "tbody", "The body rows of a table."),
		entry("TFoot", "tfoot", "The footer rows of a table, such as totals."),
		entry("Tr", "tr", "A row of cells."),
		entry("Th", "th", "A header cell; its scope says whether it heads a column or a row."),
		entry("Td", "td", "A data cell."),
		entry("ColGroup", "colgroup", "A group of columns."),
		entry("Col", "col", "One column, for styling every cell in it."),
	}},
	{Group: VectorGraphicsGroup, Path: "/elements/vector-graphics", Entries: []catalogueEntry{
		entry("Svg", "svg", "An SVG drawing."),
		entry("SvgString", "svg", "An SVG drawing parsed from markup, such as an embedded .svg file."),
	}},
	{Group: DocumentGroup, Path: "/elements/document", Entries: []catalogueEntry{
		entry("Html", "html", "The root of the document."),
		entry("Head", "head", "The document's metadata."),
		entry("Body", "body", "The document's content."),
		entry("Title", "title", "The document's title, shown in the browser's tab."),
		entry("Meta", "meta", "Metadata, such as the character set, the viewport or a description."),
		entry("Link", "link", "A related resource, such as a stylesheet or an icon."),
		entry("Style", "style", "A stylesheet written in the page."),
		entry("Script", "script", "A script, written in the page or loaded from a file."),
		entry("NoScript", "noscript", "Content shown when scripts do not run."),
		entry("Base", "base", "The address relative links start from."),
		entry("Fragment", "", "Several elements with no element around them."),
	}},
}
