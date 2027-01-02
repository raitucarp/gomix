package print_document

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// SectionComponent is a part of a print document: content shown only on
// screen or only on paper, a page break, or content kept on one page.
type SectionComponent struct {
	element *element.HtmlElement
}

// ScreenOnly renders content shown on screen and left off the paper, such
// as a print button or a form that changes the document.
func ScreenOnly(children ...components.IsComponent) *SectionComponent {
	return section(partScreenOnly, children)
}

// PrintOnly renders content shown only on paper, such as a line with the
// address the page was printed from.
func PrintOnly(children ...components.IsComponent) *SectionComponent {
	return section(partPrintOnly, children)
}

// KeepTogether renders content printed on one page when it fits, such as a
// heading with the paragraph after it.
func KeepTogether(children ...components.IsComponent) *SectionComponent {
	return section(partKeepTogether, children)
}

// PageBreak starts a new page when printed; it shows nothing on screen.
func PageBreak() *SectionComponent {
	return section(partPageBreak, nil)
}

func section(part string, children []components.IsComponent) *SectionComponent {
	tag := element.Div().Element()
	recipe.Part(tag, part)
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &SectionComponent{element: tag}
}

// Element returns the section's element.
func (section *SectionComponent) Element() *element.HtmlElement { return section.element }

// Component returns the section for utility styles.
func (section *SectionComponent) Component() *components.Comp {
	return &components.Comp{El: section.element}
}
