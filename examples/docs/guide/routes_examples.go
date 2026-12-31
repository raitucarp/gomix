package guide

// guideAddress is the address of a guide of this site.
type guideAddress struct {
	Guide string `route:"guide"`
}

// guideRoute is the page of each guide of this site.
var guideRoute = NewRoute[guideAddress]("/guides/{guide}")

// catalogueAddress is a page of a catalogue, the guide's example of a
// query string.
type catalogueAddress struct {
	Section string   `route:"section"`
	Page    int      `query:"page"`
	Tags    []string `query:"tag"`
}

// catalogueRoute is the catalogue's route.
var catalogueRoute = NewRoute[catalogueAddress]("/catalogue/{section}")

func linkFromAnAddress() IsComponent {
	return guideRoute.Link(guideAddress{Guide: "static-generation"}, Text("Static generation and deployment"))
}

func addressesWithQueries() IsComponent {
	return Ul(
		Li(Code(Text(catalogueRoute.Href(catalogueAddress{Section: "lamps"})))),
		Li(Code(Text(catalogueRoute.Href(catalogueAddress{Section: "lamps", Page: 2})))),
		Li(Code(Text(catalogueRoute.Href(catalogueAddress{Section: "garden chairs", Page: 3, Tags: []string{"oak", "folding"}})))),
	)
}
