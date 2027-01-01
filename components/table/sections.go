package table

import "github.com/raitucarp/gomix/element"

// SectionComponent is a group of a table's rows: its header, a body or
// its footer.
type SectionComponent struct {
	element *element.HtmlElement
}

// Header renders the rows that name the columns, a thead.
func Header(rows ...*RowComponent) *SectionComponent {
	return section(element.THead().Element(), partHeader, rows)
}

// Body renders rows of data, a tbody. A table can have several bodies.
func Body(rows ...*RowComponent) *SectionComponent {
	return section(element.TBody().Element(), partBody, rows)
}

// Footer renders the rows that sum up the columns, a tfoot.
func Footer(rows ...*RowComponent) *SectionComponent {
	return section(element.TFoot().Element(), partFooter, rows)
}

func section(element *element.HtmlElement, part string, rows []*RowComponent) *SectionComponent {
	recipe.Part(element, part)
	for _, row := range rows {
		element.Children(row.element)
	}
	return &SectionComponent{element: element}
}

// Element returns the section's element.
func (section *SectionComponent) Element() *element.HtmlElement { return section.element }
