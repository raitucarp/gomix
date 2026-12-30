package utility

// previewKind is what a family of utilities is shown on: a box, a line of
// text, or nothing when its effect cannot be seen on its own.
type previewKind int

const (
	noPreview previewKind = iota
	boxPreview
	textPreview
)

// previewKinds are the families whose utilities a preview can show.
var previewKinds = map[string]previewKind{
	"border-radius":               boxPreview,
	"border-width":                boxPreview,
	"border-style":                boxPreview,
	"outline-width":               boxPreview,
	"outline-style":               boxPreview,
	"outline-offset":              boxPreview,
	"box-shadow":                  boxPreview,
	"inset box-shadow":            boxPreview,
	"ring (a box-shadow outline)": boxPreview,
	"opacity":                     boxPreview,
	"filter":                      boxPreview,
	"filter: drop-shadow":         boxPreview,
	"rotate":                      boxPreview,
	"scale":                       boxPreview,
	"transform: skew":             boxPreview,
	"cursor":                      boxPreview,
	"font-family":                 textPreview,
	"font-size":                   textPreview,
	"font-style":                  textPreview,
	"font-weight":                 textPreview,
	"font-stretch":                textPreview,
	"letter-spacing":              textPreview,
	"text-decoration-line":        textPreview,
	"text-decoration-style":       textPreview,
	"text-decoration-thickness":   textPreview,
	"text-underline-offset":       textPreview,
	"text-transform":              textPreview,
	"text-shadow":                 textPreview,
}

// familyPreview shows each utility of a family applied to a sample, under
// its name, or nothing when the family's effect cannot be seen on a
// sample of its own.
func familyPreview(property string, names []string) *HtmlElement {
	kind := previewKinds[property]
	if kind == noPreview || len(names) == 0 {
		return nil
	}
	row := Div().Element().Style(previewRowStyle...)
	for _, name := range names {
		sample := Div().Element().Style(append(append([]ApplyProp{}, previewBoxStyle...), utilityFunctions[name]())...)
		if kind == textPreview {
			sample = Span(Text("Typed HTML in Go")).Element().Style(append(append([]ApplyProp{}, previewTextStyle...), utilityFunctions[name]())...)
		}
		row.Children(Div(
			sample,
			Span(Text(name)).Element().Style(previewNameStyle...),
		).Element().Style(previewTileStyle...))
	}
	return row
}

var (
	previewRowStyle = []ApplyProp{
		CssFlex(), FlexWrap(), Gap(6), CssP(6), Mb(4), Border(), BorderColor(TokenEdgeFaint), RoundedXl(), BgColor(TokenSurfaceSoft),
	}
	previewTileStyle = []ApplyProp{CssFlex(), FlexCol(), ItemsCenter(), Gap(3)}
	previewBoxStyle  = []ApplyProp{W(16), H(16), BgColor(TokenPaletteFill), BorderColor(TokenEdgeStrong), OutlineColor(TokenPaletteInk)}
	previewTextStyle = []ApplyProp{TextLg(), TextColor(TokenInk)}
	previewNameStyle = []ApplyProp{FontMono(), TextXs(), TextColor(TokenInkSoft)}
)
