package reference

import (
	"github.com/raitucarp/gomix/element"
	"strings"
)

// declaration is one documented declaration: its name, linked to itself,
// what kind it is and where its source is, then its signature and its doc
// comment. A block of several constants or variables has no name of its
// own: its code names them. A type's name is an h3, which puts it in the page's table of
// contents; any other name is an h4.
func declaration(documented ReferencePackage, item ReferenceItem) *HtmlElement {
	id := anchor(item)
	head := Div().Element().Style(declarationHeadStyle...)
	if !strings.Contains(item.Name, ",") {
		head.Children(nameHeading(item, A(Text(displayName(item))).Href("#"+id).Element().Style(declarationNameStyle...)).Id(element.ElementIdentifier(id)))
	}
	head.Children(
		Span(Span(Icon(kindIcons[item.Kind]()).SizeXs()).Element().Aria("hidden", "true").Element().Style(kindIconStyle...), Text(kindLabels[item.Kind])).Element().Style(kindStyle...),
		A(Text(item.File)).Href(itemSource(documented, item)).Element().
			Title("Read the source").Style(sourceStyle...),
	)
	blocks := []IsElement{head, signature(item)}
	blocks = append(blocks, comment(item.Documentation)...)
	entry := Div(blocks...).Element().Style(declarationStyle...)
	if strings.Contains(item.Name, ",") {
		// A block of several values is named by its code, not a heading.
		entry.Id(element.ElementIdentifier(id)).Style(ScrollMt(24))
	}
	return entry
}

// nameHeading sets a declaration's name in its heading.
func nameHeading(item ReferenceItem, name IsElement) *HtmlElement {
	if item.Kind == DeclarationType {
		return H3(name).Element().Style(declarationHeadingStyle...)
	}
	return H4(name).Element().Style(declarationHeadingStyle...)
}

// displayName is the name a declaration is listed under: a method without
// its type, which the section it sits in already names.
func displayName(item ReferenceItem) string {
	if item.Kind == DeclarationMethod {
		if _, method, found := strings.Cut(item.Name, "."); found {
			return method
		}
	}
	return item.Name
}

// signature shows a declaration's source, highlighted, with the name it
// declares in bold, so the eye finds it in a long parameter list. A block
// of several constants or variables names them all, so none stands out.
func signature(item ReferenceItem) *HtmlElement {
	block := HighlightCode(item.Declaration).Language(HighlightLanguageGo).Wrap()
	if item.Kind != DeclarationConstant && item.Kind != DeclarationVariable {
		block.Emphasize(displayName(item))
	}
	return block.Element().Style(signatureStyle...)
}

// kindLabels name each kind of declaration in its badge.
var kindLabels = map[DeclarationKind]string{
	DeclarationConstant: "const",
	DeclarationVariable: "var",
	DeclarationType:     "type",
	DeclarationFunction: "func",
	DeclarationMethod:   "method",
}

var (
	declarationStyle        = []ApplyProp{Py(5), BorderT(), BorderColor(TokenEdgeFaint)}
	declarationHeadStyle    = []ApplyProp{CssFlex(), ItemsBaseline(), Gap(3), FlexWrap()}
	declarationHeadingStyle = []ApplyProp{M(0), ScrollMt(24), TextBase(), FontSemibold(), FontMono(), MinW(0), WrapBreakWord()}
	declarationNameStyle    = []ApplyProp{TextColor(TokenInk), NoUnderline(), Hover(TextColor(TokenPaletteInk))}
	kindIconStyle           = []ApplyProp{CssFlex()}
	kindStyle               = []ApplyProp{
		InlineFlex(), ItemsCenter(), Gap(1), SelfCenter(), Px(1.5), Py(0.5), RoundedMd(), FontMono(), TextXs(), TextColor(TokenPaletteInk), BgColor(TokenPaletteSurfaceSoft),
	}
	sourceStyle = []ApplyProp{
		MlAuto(), FontMono(), TextXs(), TextColor(TokenInkFaint), NoUnderline(), Hover(TextColor(TokenPaletteInk), Underline()),
	}
	signatureStyle = []ApplyProp{
		M(0), Mt(3), Px(4), Py(3), RoundedLg(), Border(), BorderColor(TokenEdgeFaint), FontMono(), TextSm(), Leading(6),
	}
)
