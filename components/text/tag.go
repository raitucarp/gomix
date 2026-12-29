package text

// Tag is the element a text renders as.
type Tag string

const (
	// Paragraph renders a paragraph, the default.
	Paragraph Tag = "p"
	// Span renders inline text within another block.
	Span Tag = "span"
	// Label renders the label of a form control.
	Label Tag = "label"
	// Strong renders text of strong importance.
	Strong Tag = "strong"
	// Small renders side comments and fine print.
	Small Tag = "small"
)
