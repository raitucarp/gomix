package highlight

// The classes and attributes a highlighted block uses.
const (
	// containerClass marks a highlighted <pre>.
	containerClass = "gomix-syntax"
	// lineClass marks each line of a highlighted block.
	lineClass = "gomix-syntax__line"
	// tokenClassPrefix starts the class of each token, followed by its
	// type, as in gomix-syntax__keyword-type.
	tokenClassPrefix = "gomix-syntax__"

	// languageAttribute names the language of a block.
	languageAttribute = "data-language"
	// lineNumbersAttribute numbers the lines of a block.
	lineNumbersAttribute = "data-line-numbers"
	// highlightLinesAttribute lists the lines to mark, as in "3,5-7".
	highlightLinesAttribute = "data-highlight-lines"
	// highlightedAttribute marks a line listed in highlightLinesAttribute.
	highlightedAttribute = "data-highlighted"
	// transparentAttribute keeps the background around a block.
	transparentAttribute = "data-transparent"
	// wrapAttribute breaks long lines instead of scrolling sideways.
	wrapAttribute = "data-wrap"
	// emphasizeAttribute lists the words to set in bold, separated by
	// spaces: the first token of each.
	emphasizeAttribute = "data-emphasize"
	// emphasisClass marks an emphasized token.
	emphasisClass = "gomix-syntax__emphasis"
)
