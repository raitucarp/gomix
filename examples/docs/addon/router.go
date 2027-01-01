package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   13,
		Slug:    "router",
		Title:   "Router",
		Summary: "Move between pages without reloading them, swapping only what changes.",
		Icon:    AddonIcon("router"),
		Content: routerPage,
	})
}

func routerPage() IsComponent {
	return Content(
		Headline("Router"),
		Lead("Every gomix page is a whole page, served or written to a file. The router keeps it that way and still moves between pages without reloading them: it fetches the next page and swaps only the parts that change, so the rest keeps its scroll, its open menus and what the reader typed."),
		Note("This site uses the router. Follow any link in the sidebar: the sidebar stays where it is, and only the page beside it changes."),

		Subheading("Install"),
		Paragraph("RouterAddon adds the router to every page, and htmx with it, which loads the parts of a page that come later, made with RouterDeferred. Its options change how it behaves everywhere: RouterViewTransitions animates each swap, and RouterDefaultPreload says when pages are fetched ahead of the click."),
		CodeListing(routerInstallSnippet),

		Subheading("Outlets"),
		Paragraph("Router takes a component and returns a builder, like Motion and Htmx. Outlet marks the component as a part of the page that changes from page to page, and names the frame that holds it. Two pages whose outlets share a name share what is around them, so going between them swaps the outlet alone."),
		CodeListing(routerOutletsSnippet),
		Paragraph("Outlets nest, and the router swaps the deepest pair the two pages share. Going from Button to Card swaps the article alone, inside the outlet named components; going to a page of another section, whose inner outlet has another name, swaps the outer outlet with its sidebar. The header around them never changes."),
		Paragraph("Each page names its outlets the same way, so the router needs no list of routes: it compares the page on show with the next one. A page with no outlet in common loads the ordinary way."),

		Subheading("Try it"),
		Paragraph("The harbour walk is three pages that share everything but one card. Write a note on the first, then walk to the next stop: the note stays, because only the card is swapped. The tab's title changes, and the address and the Back button work as for any page."),
		pageLinks(pageLink{"Take the harbour walk", routerDemoRoute.Href(routerDemoAddress{Stop: harbourStops[0].slug})}),

		Subheading("Links that follow the page"),
		Paragraph("A link outside the outlets stays as the reader moves, so it would go on saying it is the current page. Current keeps aria-current on the right links after each swap: CurrentPage marks a link on the page it points to, CurrentSection on every page under its address. Mark the current link as well, for the first load."),
		CodeListing(routerCurrentSnippet),

		Subheading("Fetching ahead of the click"),
		Paragraph("Most of the wait for a page is the request. The router starts it before the click, as the reader shows the intent to follow a link, and keeps the page for half a minute, so the click often finds it there. Preload says when, for a link or for every link in a region, and each value has its own method:"),
		Bullets(
			"PreloadOnIntent(), the default: as the pointer rests on the link for a moment, or the link takes focus or a touch.",
			"PreloadOnSight(): as soon as the link scrolls into view, for the few links a reader is all but sure to follow.",
			"PreloadNever(): only on the click, for pages that are costly to make.",
		),
		Paragraph("A reader whose browser asks to save data gets no preloading. NoRouting makes the links in a region load their pages the ordinary way, such as links to pages that run scripts of their own as they load."),
		CodeListing(routerPreloadSnippet),

		Subheading("Parts that load later"),
		Paragraph("Some of a page is slow to make or seldom read: reviews, a timetable, the news at the foot of a page. RouterDeferred leaves it out of the page and loads it after, from a fragment served with FragmentAt, which a static build writes too. Pending is shown until it arrives, and Failed if it cannot load."),
		Bullets(
			"OnLoad(), the default: as soon as the page has loaded.",
			"OnSight(): once the part scrolls into view, for content far down a page.",
			"OnIntent(): once the pointer comes onto the part, or focus or a touch comes into it. Give Pending something to focus, such as a button, so a keyboard reaches it.",
			"TriggeredBy(...): any htmx trigger, such as HtmxEvery to load it again every half minute.",
		),
		CodeListing(routerDeferredSnippet),
		Paragraph("The part is a live region from the start, marked busy while it loads, so screen readers wait for the content and read it when it arrives, or read Failed's message. The content takes Pending's place, so nothing on the page moves but the part itself. Failed's content waits in an inert template, out of the page until it is needed."),
		Example("Reviews that load with the page", routerDeferredReviews),
		Example("A timetable loaded on intent", routerDeferredTimetable),
		Paragraph("Point at the button, or tab to it, and the timetable is fetched before the click."),
		Example("A part that cannot load", routerDeferredWithdrawn),
		Paragraph("Nothing is served at this part's address, so the request fails and the part shows Failed's message. The rest of the page is untouched."),

		Subheading("View transitions"),
		Paragraph("With RouterViewTransitions, each swap is a view transition: the old page fades into the new. TransitionName names an element, and when both pages hold an element of that name, the swap moves one into the other instead. The harbour walk's picture does that. Browsers without view transitions, and readers who ask for reduced motion, get the swap without animation."),
		CodeListing(routerTransitionsSnippet),

		Subheading("What a reload would do"),
		Paragraph("A swap does what loading the page would have done, so readers and assistive technology see no difference:"),
		Bullets(
			"The tab's title, the description and the page's styles become the next page's.",
			"Focus moves to the new page's heading, and screen readers hear its title.",
			"The page scrolls to the top, or to the #anchor in the address. Back returns to where the reader was.",
			"Open dialogs and popovers close.",
			"Scripts and stylesheets the next page needs, such as a chart's library, are added before the swapped content is announced.",
			"A thin bar shows along the top while a page takes longer than a glance to arrive.",
		),
		Paragraph("Links to other sites, links that open elsewhere, downloads, a request that fails, a reply that is not a page, a page in another language and a page that runs other scripts all load the ordinary way."),

		Subheading("Scripts on swapped content"),
		Paragraph("After each swap, the router fires gomix:navigated on every outlet it swapped, and htmx handles the outlet's attributes. Alpine starts on new markup by itself. A script of your own that sets elements up once the page loads does the same on the event; the addons of gomix already do."),
		CodeListing(routerEventSnippet),

		Subheading("Links checked by the compiler"),
		Paragraph("The router follows any link to a page of the site. Typed routes make those links safe: the address is a struct, so a link to a page that does not exist fails to compile."),
		ExternalLink("Read the typed routes guide", "/guides/typed-routes"),
	)
}
