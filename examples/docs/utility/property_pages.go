package utility

import "strings"

func init() {
	order := 10
	for _, category := range utilityCategories {
		for _, family := range category.Families {
			// Any property stands with the pages about styling as a whole,
			// rather than alone in a group.
			group, at := category.Group, order
			if category.Group == AnyPropertyGroup {
				group, at = nil, 5
			}
			Register(DocumentationPage{
				Section:    Styles,
				Order:      at,
				Slug:       propertySlug(family.Property),
				Title:      propertyTitle(family.Property),
				Summary:    propertyDescriptions[family.Property],
				Group:      group,
				SourceFile: "utility/property_examples.go",
				Content:    func() IsComponent { return propertyPage(family) },
			})
			order++
		}
	}
}

// propertyTitle names a property's page: the property itself, or a name
// from propertyTitles where the family is not one property.
func propertyTitle(property string) string {
	if title, found := propertyTitles[property]; found {
		return title
	}
	return property
}

// propertySlug turns a property's title into its page's path: "top, right,
// bottom, left" becomes "top-right-bottom-left".
func propertySlug(property string) string {
	title := strings.ToLower(propertyTitle(property))
	title = strings.NewReplacer(",", "", ":", "", "(", "", ")", "").Replace(title)
	return strings.Join(strings.Fields(title), "-")
}

// propertyPage shows one property: what it does, every utility that writes
// it with the CSS each one writes, a preview of each where it can be seen,
// and examples of it in use, on hover and from a breakpoint.
func propertyPage(family utilityFamily) IsComponent {
	blocks := []IsElement{
		Headline(propertyTitle(family.Property)),
		Lead(propertyDescriptions[family.Property]),
		Subheading("Quick reference"),
		quickReference(family),
	}
	if family.OtherForms != "" {
		blocks = append(blocks, Paragraph("Each utility also comes as "+family.OtherForms+"."))
	}
	if colours := propertyColours[family.Property]; len(colours) > 0 {
		blocks = append(blocks, Subheading("Colours"), colourPalette(family.Property, colours))
	}
	if examples := propertyExamples[family.Property]; len(examples) > 0 {
		blocks = append(blocks, Subheading("Examples"))
		for _, example := range examples {
			blocks = append(blocks, propertyExampleBlock(family.Property, example))
		}
	}
	blocks = append(blocks, RelatedLinks(
		RelatedLink{Title: "How utilities are named and applied", Path: "/styles/"},
		RelatedLink{Title: "Variants: hover, breakpoints, dark mode and more", Path: "/styles/variants"},
		RelatedLink{Title: "Reference: every function of the styles package", Path: "/reference/styles"},
	))
	return Content(blocks...)
}

// quickReference lists every call of a family's utilities, the CSS it
// writes and, where it can be seen, a preview.
func quickReference(family utilityFamily) *HtmlElement {
	sample, previewed := propertySamples[family.Property]
	columns := []string{"Utility", "CSS"}
	if previewed {
		columns = append(columns, "Preview")
	}
	var rows [][]IsElement
	for _, call := range propertyCalls[family.Property] {
		row := []IsElement{
			Code(Text(call.Source)).Element().Style(utilityNameStyle...),
			Pre(Text(Declarations(call.Make()))).Element().Style(declarationStyle...),
		}
		if previewed {
			row = append(row, Div(sample(call.Make())).Element().Style(previewCellStyle...))
		}
		rows = append(rows, row)
	}
	return ElementTable(columns, rows...)
}

// colourPalette shows a colour property's utility for each colour scale
// at step 700, the step of solid fills.
func colourPalette(property string, colours []colourScale) *HtmlElement {
	sample, previewed := propertySamples[property]
	cards := []IsElement{}
	for _, colour := range colours {
		card := Div(Code(Text(colour.Name + "(700)")).Element().Style(swatchNameStyle...)).Element().Style(swatchStyle...)
		if previewed {
			card.Children(Div(sample(colour.Make(700))).Element().Style(swatchPreviewStyle...))
		}
		cards = append(cards, card)
	}
	return Div(
		Paragraph("Each scale takes a step: 25 and 50, the lightest, then 100 to 900 in hundreds, then 950, the darkest; 700 is the solid fill. Each also comes as Alpha, Dark and DarkAlpha: "+colours[0].Name+"Alpha(700), "+colours[0].Name+"Dark(700). The last eight, Emerald to Taupe, are the Tailwind CSS palettes: they take 50 to 950 and come in no other form."),
		Div(cards...).Element().Style(paletteStyle...),
	).Element()
}

// exampleTitles name the examples by what they show.
var exampleTitles = map[string]string{
	"basic":      "Basic usage",
	"hover":      "Applying on hover",
	"responsive": "Responsive design",
}

// exampleLeads say what each example shows.
var exampleLeads = map[string]string{
	"basic":      "Pass the utility to Style, with the utilities that give the sample its size and colour.",
	"hover":      "Wrap a utility in Hover to apply it only while the pointer is over the element. Move the pointer over the preview to see it.",
	"responsive": "Wrap a utility in Md to apply it from the medium breakpoint, 48rem, up. Widen the window past it to see the change.",
}

// propertyExampleBlock shows one example with its preview, its Go and the
// CSS its element is given.
func propertyExampleBlock(property string, example propertyExample) *HtmlElement {
	_, previewed := propertySamples[property]
	return Div(
		Paragraph(exampleLeads[example.Name]),
		SourceExample(exampleTitles[example.Name], example.Source, example.Make(), RuleSet(".example", example.Styles()...), previewed),
	).Element()
}

var (
	utilityNameStyle   = []ApplyProp{FontMono(), TextSm(), WhitespaceNowrap(), TextColor(TokenInk)}
	declarationStyle   = []ApplyProp{FontMono(), TextXs(), WhitespacePreWrap(), WrapAnywhere(), TextColor(TokenInkSoft), M(0)}
	previewCellStyle   = []ApplyProp{CssFlex(), ItemsCenter(), MinW(32), MaxW(80), OverflowHidden()}
	paletteStyle       = []ApplyProp{CssGrid(), GridColsAutoFit(Rem(9)), Gap(3), Mb(8)}
	swatchStyle        = []ApplyProp{CssFlex(), FlexCol(), Gap(2), CssP(3), Border(), BorderColor(TokenEdgeFaint), RoundedLg()}
	swatchNameStyle    = []ApplyProp{FontMono(), TextXs(), TextColor(TokenInkSoft)}
	swatchPreviewStyle = []ApplyProp{CssFlex(), ItemsCenter(), JustifyCenter(), MinH(16), OverflowHidden()}
)
