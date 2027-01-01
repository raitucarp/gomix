package site

import (
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"reflect"
	"runtime"
	"strconv"
)

// Example renders a live example in a Preview tab and the code that
// produced it in a Code tab. The code is the example function's own
// source, extracted when the site is generated, so what is shown is what
// ran.
func Example(title string, render func() IsComponent) *HtmlElement {
	source := sourceOf(render)
	return Section(
		written(H3(Text(title)).Element().Style(exampleTitleStyle...), title),
		Tabs(
			TabsList(
				TabsTrigger("preview", Icon(LuEye()).SizeSm(), Translation(SiteMessages.Preview())),
				TabsTrigger("code", Icon(LuCode()).SizeSm(), Translation(SiteMessages.Code())),
			),
			TabsContent("preview", Div(
				Div(render().Element()).Element().Style(exampleScrollerStyle...),
			).Element().Style(exampleCanvasStyle...)),
			TabsContent("code", CodeListing(source)),
		).Id(element.ElementIdentifier(exampleId(render))).VariantLine().SizeSm(),
	).Element().Style(exampleStyle...)
}

// exampleId names an example's tabs after its function, so every example
// on a page has its own.
func exampleId(render func() IsComponent) string {
	hash := fnv.New32a()
	hash.Write([]byte(functionName(render)))
	return "example-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// sourceOf finds a function's source among those the generator extracted.
func sourceOf(function func() IsComponent) string {
	return sourceNamed(functionName(function))
}

// sourceNamed is the source of the example function with the full name
// name.
func sourceNamed(name string) string {
	source, found := exampleSources[name]
	if !found {
		panic("no source for " + name + ": run go generate")
	}
	return source
}

// functionName is a function's full name, such as
// github.com/raitucarp/gomix/examples/docs/component.basicButton.
func functionName(function any) string {
	return runtime.FuncForPC(reflect.ValueOf(function).Pointer()).Name()
}

var (
	exampleStyle       = []ApplyProp{Mb(10)}
	exampleTitleStyle  = []ApplyProp{TextBase(), FontSemibold(), Mb(3)}
	exampleCanvasStyle = []ApplyProp{
		Relative(), Px(6), Py(8), Mt(3), Border(), BorderColor(TokenEdgeFaint), RoundedXl(), BgColor(TokenSurface),
	}
	// exampleScrollerStyle scrolls a wide example sideways inside the
	// canvas. It is not positioned, so it does not clip what an example
	// pins to the canvas, such as an indicator on its corner. Its padding,
	// taken back by a negative margin, leaves room for what pokes a little
	// past the example's edge, which scrolling would clip: a badge pinned
	// to an avatar, a focus ring, a shadow.
	exampleScrollerStyle = []ApplyProp{OverflowXAuto(), OverflowYHidden(), MinW(0), CssP(3), NegM(3)}
)
