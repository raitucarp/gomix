package site

import (
	"reflect"
	"runtime"
)

// Example renders a live example with the code that produced it under it.
// The code is the example function's own source, extracted when the site
// is generated, so what is shown is what ran.
func Example(title string, render func() IsComponent) *HtmlElement {
	return Section(
		H3(Text(title)).Element().Style(exampleTitle...),
		Div(render().Element()).Element().Style(exampleCanvas...),
		CodeListing(sourceOf(render)),
	).Element().Style(exampleStyle...)
}

// sourceOf finds a function's source among those the generator extracted.
func sourceOf(function func() IsComponent) string {
	name := runtime.FuncForPC(reflect.ValueOf(function).Pointer()).Name()
	source, found := exampleSources[name]
	if !found {
		panic("no source for " + name + ": run go generate")
	}
	return source
}
