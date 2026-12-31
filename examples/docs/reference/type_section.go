package reference

import "strconv"

// typeSection documents a type, then what belongs to it: its constants and
// variables, the functions that make one and its methods. A type with many
// methods folds them away under their count.
func typeSection(documented ReferencePackage, typ ReferenceType) *HtmlElement {
	section := Div(declaration(documented, typ.ReferenceItem)).Element().Style(typeSectionStyle...)
	belonging := Div().Element().Style(belongingStyle...)
	belonging.Children(declarationList(documented, typ.Constants)...)
	belonging.Children(declarationList(documented, typ.Variables)...)
	belonging.Children(declarationList(documented, typ.Constructors)...)
	if len(typ.Methods) > foldMethodsAfter {
		belonging.Children(Details(
			Summary(Text(strconv.Itoa(len(typ.Methods))+" methods")).Element().Style(methodsSummaryStyle...),
			Div(declarationList(documented, typ.Methods)...),
		).Element().Style(methodsStyle...))
	} else {
		belonging.Children(declarationList(documented, typ.Methods)...)
	}
	if len(typ.Constants)+len(typ.Variables)+len(typ.Constructors)+len(typ.Methods) > 0 {
		section.Children(belonging)
	}
	return section
}

// foldMethodsAfter is the most methods a type shows without folding them.
const foldMethodsAfter = 24

var (
	typeSectionStyle    = []ApplyProp{Mt(2)}
	belongingStyle      = []ApplyProp{Ml(4), Pl(4), BorderL(ValuePx(2)), BorderColor(TokenEdgeFaint)}
	methodsStyle        = []ApplyProp{Py(3), BorderT(), BorderColor(TokenEdgeFaint)}
	methodsSummaryStyle = []ApplyProp{
		CursorPointer(), TextSm(), FontMedium(), TextColor(TokenPaletteInk), Hover(Underline()),
	}
)
