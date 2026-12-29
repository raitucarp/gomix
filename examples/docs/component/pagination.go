package component

import "strconv"

func init() {
	Register(ComponentPage{
		Name:        "Pagination",
		Summary:     "The controls that move through a list split into pages.",
		AlsoKnownAs: []string{"Pager", "Page navigation"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicPagination),
			Demonstrate("Links to pages", linkedPagination),
			Demonstrate("Variants", paginationVariants),
			Demonstrate("Sizes", paginationSizes),
			Demonstrate("More pages around the current one", widePagination),
			Demonstrate("Compact", compactPagination),
			Demonstrate("Palettes", paginationPalettes),
		},
		Parts: []AnatomyPart{
			Anatomy("Pagination", "nav", "The navigation landmark holding the controls, and the current page."),
			Anatomy("Previous and next triggers", "button or a", "Move one page back or forward; disabled at the ends."),
			Anatomy("Page items", "button or a", "Go to a page; the current one is marked with aria-current."),
			Anatomy("Ellipsis", "span", "Stands for the pages between the ones shown."),
			Anatomy("Page text", "span", "In compact pagination, says which page is shown, such as 3 of 12."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus through the triggers and pages."),
			Keystroke("Enter, Space", "Goes to the focused page."),
		},
		Accessibility: []string{
			"The controls are a navigation landmark labelled Pagination; Label renames it.",
			"Each page is labelled for assistive technology, such as Page 4, and the current page is marked with aria-current=page.",
			"With LinkTo every page is a plain link, so paging works without JavaScript and every page has its own address.",
		},
	})
}

func basicPagination() IsComponent {
	return Pagination(120).PageSize(10).Page(3)
}

func linkedPagination() IsComponent {
	return Pagination(480).PageSize(20).Page(7).LinkTo(func(page int) string {
		return "?page=" + strconv.Itoa(page)
	})
}

func paginationVariants() IsComponent {
	return Div(
		Pagination(90).Page(4).VariantSolid(),
		Pagination(90).Page(4).VariantOutline(),
		Pagination(90).Page(4).VariantSubtle(),
	).Element().Style(CssGrid(), Gap(4))
}

func paginationSizes() IsComponent {
	return Div(
		Pagination(90).Page(4).SizeSmall(),
		Pagination(90).Page(4).SizeMedium(),
		Pagination(90).Page(4).SizeLarge(),
	).Element().Style(CssGrid(), Gap(4))
}

func widePagination() IsComponent {
	return Div(
		Pagination(500).Page(25).SiblingCount(2),
		Pagination(500).Page(25).BoundaryCount(2),
	).Element().Style(CssGrid(), Gap(4))
}

func compactPagination() IsComponent {
	return Pagination(120).Page(3).Compact()
}

func paginationPalettes() IsComponent {
	return Div(
		Pagination(60).Page(2).PaletteBlue(),
		Pagination(60).Page(2).PaletteGreen(),
		Pagination(60).Page(2).VariantSubtle().PalettePink(),
	).Element().Style(CssGrid(), Gap(4))
}
