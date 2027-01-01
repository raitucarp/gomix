package site

import (
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
)

// SourceExample shows a generated example in tabs: the element itself
// unless preview is false, the Go that made it, and the CSS its utilities
// write. The source and the element come from the same generated code, so
// what is shown is what ran.
func SourceExample(title string, source string, made *HtmlElement, css string, preview bool) *HtmlElement {
	id := sourceExampleId(title + source)
	triggers := []*TabsTriggerComponent{}
	contents := []*TabsContentComponent{}
	if preview {
		triggers = append(triggers, TabsTrigger("preview", Icon(LuEye()).SizeSm(), Translation(SiteMessages.Preview())))
		contents = append(contents, TabsContent("preview", Div(made).Element().Style(exampleCanvasStyle...)))
	}
	triggers = append(triggers,
		TabsTrigger("code", Icon(LuCode()).SizeSm(), Text("Go")),
		TabsTrigger("css", Icon(LuPaintbrush()).SizeSm(), Text("CSS")),
	)
	contents = append(contents,
		TabsContent("code", CodeListing(source)),
		TabsContent("css", codeWindow("styles.css", css, HighlightLanguageCss)),
	)
	return Section(
		H3(Text(title)).Element().Style(exampleTitleStyle...),
		Tabs(TabsList(triggers...), contents...).Id(element.ElementIdentifier(id)).VariantLine().SizeSm(),
	).Element().Style(exampleStyle...)
}

// sourceExampleId names an example's tabs after its title and source.
func sourceExampleId(text string) string {
	hash := fnv.New32a()
	hash.Write([]byte(text))
	return "example-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}
