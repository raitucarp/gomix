package site

import "github.com/raitucarp/gomix/element"

// ElementExample shows an element example in three tabs: the element
// itself, the Go that made it, and the HTML it renders.
func ElementExample(title string, render func() IsComponent) *HtmlElement {
	return elementExample(title, render, true)
}

// CodeExample shows the Go of an example and the HTML it renders, for an
// element a preview inside the page cannot show, such as the head.
func CodeExample(title string, render func() IsComponent) *HtmlElement {
	return elementExample(title, render, false)
}

func elementExample(title string, render func() IsComponent, preview bool) *HtmlElement {
	made := render().Element()
	triggers := []*TabsTriggerComponent{}
	contents := []*TabsContentComponent{}
	if preview {
		triggers = append(triggers, TabsTrigger("preview", Icon(LuEye()).SizeSm(), Translation(SiteMessages.Preview())))
		contents = append(contents, TabsContent("preview", Div(
			Div(made).Element().Style(exampleScrollerStyle...),
		).Element().Style(exampleCanvasStyle...)))
	}
	triggers = append(triggers,
		TabsTrigger("code", Icon(LuCode()).SizeSm(), Text("Go")),
		TabsTrigger("markup", Icon(LuCodeXml()).SizeSm(), Text("HTML")),
	)
	contents = append(contents,
		TabsContent("code", CodeListing(sourceOf(render))),
		TabsContent("markup", MarkupListing(made)),
	)
	return Section(
		H3(Text(title)).Element().Style(exampleTitleStyle...),
		Tabs(TabsList(triggers...), contents...).Id(element.ElementIdentifier(element.ElementIdentifier(exampleId(render)))).VariantLine().SizeSm(),
	).Element().Style(exampleStyle...)
}

// MethodExample shows one call of an element method: the Go beside the
// HTML it renders.
func MethodExample(source string, made *HtmlElement) *HtmlElement {
	return Div(
		CodeListing(source),
		MarkupListing(made),
	).Element().Style(methodExampleStyle...)
}

var methodExampleStyle = []ApplyProp{CssGrid(), Gap(3), Mb(4), Lg(GridCols(2))}
