package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   2,
		Slug:    "htmx",
		Title:   "htmx",
		Summary: "Fetch HTML and swap it into the page, from typed attributes.",
		Content: htmxPage,
	})
}

func htmxPage() IsComponent {
	return Content(
		Script().Src(htmxScript),
		Headline("htmx"),
		Lead("htmx fetches HTML when something happens on the page, a click or a form submission, and swaps it into an element. The addon loads htmx and writes its attributes."),
		Subheading("Install"),
		Paragraph("HtmxAddon loads a release of htmx on every page:"),
		CodeListing(htmxInstallSnippet),
		Note("This page alone loads htmx, with a script element in its content, so the rest of the site does not download it."),
		Subheading("Requests and targets"),
		Paragraph("Htmx takes an element and returns a builder. Get writes hx-get, the address to fetch; Target writes hx-target, a selector for the element that receives the response. Without a target, the response replaces the element's own content."),
		Paragraph("The builder covers those two attributes so far. Set any other htmx attribute, such as hx-swap, hx-select or hx-trigger, with AddAttribute on the element."),
		Subheading("A live example"),
		Paragraph("This site is static: no server answers requests, so the button fetches another page of the site and picks one element out of it with hx-select. The swap's ignoreTitle keeps htmx from taking the fetched page's title."),
		Example("Fetch part of another page", htmxFetch),
		Paragraph("The fetched page carries its own stylesheet, which htmx leaves out; only the element arrives. It is styled by a recipe whose CSS this page already has, which is why it looks right here."),
		pageLinks(pageLink{"Open the fetched page", htmxGreetingPath}),
		Subheading("Fragments on a server"),
		Paragraph("When your app runs as a server, answer htmx with a fragment: FragmentAt serves a component on its own, without the page around it, and FragmentComponent builds it from the request."),
		CodeListing(htmxFragmentSnippet),
		Paragraph("A fragment answers only requests that carry the HX-Request header, which htmx sends; others get a 404. A static build writes pages, not fragments."),
		Paragraph("A fragment comes without CSS. A page turns its elements' styles into one stylesheet; a fragment is sent as it is, its elements still carrying the data-style attributes that stylesheet would be made from, and their classes match no rule the page has. Style fragment content with recipes or classes the page already uses."),
		pageLinks(
			pageLink{"Guide: htmx fragments", "/guides/htmx"},
			pageLink{"Tutorial: a dashboard that refreshes a panel with a fragment", "/tutorials/dashboard"},
		),
	)
}
