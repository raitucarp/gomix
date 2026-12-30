package reference

import (
	"strconv"
	"strings"
)

func init() {
	Register(DocumentationPage{
		Section: Reference,
		Slug:    "",
		Title:   "All packages",
		Summary: "The API of every public gomix package.",
		Content: index,
	})
	for order, documented := range packages {
		Register(DocumentationPage{
			Section: Reference,
			Order:   order + 1,
			Group:   packageGroup(documented.Slug()),
			Slug:    documented.Slug(),
			Title:   documented.Slug(),
			Summary: documented.Synopsis,
			Content: func() IsComponent { return packagePage(documented) },
		})
	}
}

// packageGroup files a package under its part of the module in the
// sidebar: the addons, the components, or the core packages everything
// else is built on.
func packageGroup(slug string) string {
	switch {
	case strings.HasPrefix(slug, "addons/"):
		return "Addons"
	case slug == "components" || strings.HasPrefix(slug, "components/"):
		return "Components"
	}
	return "Core packages"
}

func index() IsComponent {
	var rows [][]string
	for _, documented := range packages {
		rows = append(rows, []string{documented.ImportPath(), strconv.Itoa(documented.Declarations()), documented.Synopsis})
	}
	return Content(
		Headline("Reference"),
		Lead("Generated from the Go source when the site is built, so it always matches the code."),
		DataTable([]string{"Package", "Declarations", "Summary"}, rows...),
	)
}

// packagePage documents one package, grouped by source file.
func packagePage(documented ReferencePackage) IsComponent {
	blocks := []IsElement{
		Headline("package " + documented.Name),
		CodeListing("import \"" + documented.ImportPath() + "\""),
	}
	blocks = append(blocks, comment(documented.Documentation)...)
	for _, group := range documented.Groups {
		blocks = append(blocks, Subheading(group.File))
		for _, item := range group.Items {
			blocks = append(blocks, CodeListing(item.Declaration))
			blocks = append(blocks, comment(item.Documentation)...)
		}
	}
	return Content(blocks...)
}

// comment renders a doc comment.
func comment(blocks []CommentBlock) []IsElement {
	var rendered []IsElement
	for _, block := range blocks {
		switch block.Kind {
		case BlockParagraph:
			rendered = append(rendered, Paragraph(block.Text))
		case BlockHeading:
			rendered = append(rendered, Minor(block.Text))
		case BlockCode:
			rendered = append(rendered, CodeListing(block.Text))
		case BlockList:
			rendered = append(rendered, Bullets(block.Items...))
		}
	}
	return rendered
}
