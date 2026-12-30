package utility

import "strings"

func init() {
	for index, category := range utilityCategories {
		Register(DocumentationPage{
			Section: Styles,
			Order:   10 + index,
			Slug:    categorySlug(category.Title),
			Title:   category.Title,
			Summary: categorySummaries[category.Title],
			Group:   "Utilities",
			Content: func() IsComponent { return categoryPage(category) },
		})
	}
}

// categorySummaries say what each group of utilities is for.
var categorySummaries = map[string]string{
	"Layout":                    "Display, position, overflow, floats, columns and the other properties that place a box.",
	"Flexbox and grid":          "Flex and grid containers and items: direction, wrapping, tracks, gaps and alignment.",
	"Spacing":                   "Padding and margin on the spacing scale, on every side or one.",
	"Sizing":                    "Width and height, their minimums and maximums, on the spacing scale and by name.",
	"Typography":                "Typefaces, sizes, weights, spacing, decoration, wrapping and the rest of how text looks.",
	"Backgrounds":               "Background colours, images, gradients, and how a background is placed and repeated.",
	"Borders":                   "Border radius, width, colour and style, dividers between children, and outlines.",
	"Effects":                   "Shadows, rings, opacity, blend modes and masks.",
	"Filters":                   "Blur, brightness, contrast and the other filters, on an element or behind it.",
	"Tables":                    "How a table's borders, spacing, layout and caption behave.",
	"Transitions and animation": "How changes animate: properties, durations, easing, delays and keyframe animations.",
	"Transforms":                "Rotate, scale, skew and translate, in two and three dimensions.",
	"Interactivity":             "Cursors, pointer events, scrolling, selection, form controls and other behaviour.",
	"SVG":                       "Fill and stroke for SVG drawings and icons.",
	"Any property":              "CSSProperty, for a declaration no utility writes yet.",
}

// categorySlug turns a group's title into its page's path: "Flexbox and
// grid" becomes "flexbox-and-grid".
func categorySlug(title string) string {
	return strings.ReplaceAll(strings.ToLower(title), " ", "-")
}

// categoryPage shows a group of utilities: for each CSS property, a
// preview where one can be seen, the CSS of each utility that takes no
// argument, and the names of those that take one.
func categoryPage(category utilityCategory) IsComponent {
	blocks := []IsElement{
		Headline(category.Title),
		Lead(categorySummaries[category.Title]),
	}
	for _, family := range category.Families {
		blocks = append(blocks, Subheading(family.Property))
		var rows [][]string
		var takingValues, plain []string
		for _, name := range family.Utilities {
			if utility, found := utilityFunctions[name]; found {
				rows = append(rows, []string{name + "()", Declarations(utility())})
				plain = append(plain, name)
			} else {
				takingValues = append(takingValues, name)
			}
		}
		if preview := familyPreview(family.Property, plain); preview != nil {
			blocks = append(blocks, preview)
		}
		if len(rows) > 0 {
			blocks = append(blocks, DataTable([]string{"Utility", "CSS"}, rows...))
		}
		if len(takingValues) > 0 {
			blocks = append(blocks, Paragraph("Taking a value: "+strings.Join(takingValues, ", ")+"."))
		}
		if family.OtherForms != "" {
			blocks = append(blocks, Paragraph("Also comes as "+family.OtherForms+"."))
		}
	}
	blocks = append(blocks, RelatedLinks(
		RelatedLink{Title: "How utilities are named and applied", Path: "/styles/"},
		RelatedLink{Title: "Variants: hover, breakpoints, dark mode and more", Path: "/styles/variants"},
		RelatedLink{Title: "Reference: every function of the styles package", Path: "/reference/styles"},
	))
	return Content(blocks...)
}

// utilityPages links to the page of each group of utilities.
func utilityPages() *HtmlElement {
	var links []RelatedLink
	for _, category := range utilityCategories {
		links = append(links, RelatedLink{Title: category.Title + ": " + strings.ToLower(categorySummaries[category.Title]), Path: "/styles/" + categorySlug(category.Title)})
	}
	return RelatedLinks(links...)
}
