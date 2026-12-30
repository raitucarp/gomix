package guide

import "strings"

// utilityReference shows every utility category as a table of its
// families.
func utilityReference() *HtmlElement {
	reference := Div().Element()
	for _, category := range utilityCategories {
		rows := [][]string{}
		for _, family := range category.Families {
			rows = append(rows, []string{family.Property, strings.Join(family.Utilities, ", "), family.OtherForms})
		}
		reference.Children(
			Minor(category.Title),
			DataTable([]string{"CSS property", "Utilities", "Also comes as"}, rows...),
		)
	}
	return reference
}
