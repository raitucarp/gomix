package markdown

import "github.com/raitucarp/gomix/element"

// settings are how one Markdown component reads and renders its source.
type settings struct {
	flavour         Flavour
	footnotes       bool
	definitionLists bool
	typographer     bool
	emoji           bool
	headingIds      bool
	hardWraps       bool
	allowHTML       bool
	bare            bool
	codeBlocks      func(language string, source string) element.IsElement
	tags            map[string]TagDefinition
}

// extensions says which extensions the settings turn on: those of the
// flavour, and those asked for one by one.
func (chosen settings) extensions() settings {
	switch chosen.flavour {
	case FlavourExtra:
		chosen.definitionLists = true
		chosen.typographer = true
		fallthrough
	case FlavourGitHub:
		chosen.footnotes = true
		chosen.emoji = true
		chosen.headingIds = true
	}
	return chosen
}
