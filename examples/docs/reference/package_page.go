package reference

import "strings"

// packagePage documents one package as go doc orders it: what the package
// is for, then its constants, variables and functions, then each type with
// what belongs to it. Declarations with a doc comment are shown in full;
// those without one are listed a line each.
func packagePage(documented ReferencePackage) IsComponent {
	blocks := packageHeader(documented)
	if overview := overviewOf(documented); len(overview) > 0 {
		blocks = append(blocks, Subheading("Overview"))
		blocks = append(blocks, comment(overview)...)
	}
	for _, part := range []struct {
		title string
		items []ReferenceItem
	}{
		{"Constants", documented.Constants},
		{"Variables", documented.Variables},
		{"Functions", documented.Functions},
	} {
		if len(part.items) == 0 {
			continue
		}
		blocks = append(blocks, Subheading(part.title))
		blocks = append(blocks, declarationList(documented, part.items)...)
	}
	if len(documented.Types) > 0 {
		blocks = append(blocks, Subheading("Types"))
		for _, typ := range documented.Types {
			blocks = append(blocks, typeSection(documented, typ))
		}
	}
	return Content(blocks...)
}

// overviewOf is the package's doc comment without its first sentence,
// which the page's lead already says.
func overviewOf(documented ReferencePackage) []CommentBlock {
	blocks := documented.Documentation
	if len(blocks) == 0 || blocks[0].Kind != BlockParagraph {
		return blocks
	}
	rest, found := strings.CutPrefix(blocks[0].Text, documented.Synopsis)
	if !found {
		return blocks
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return blocks[1:]
	}
	first := blocks[0]
	first.Text = rest
	return append([]CommentBlock{first}, blocks[1:]...)
}
