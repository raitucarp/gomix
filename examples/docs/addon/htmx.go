package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   2,
		Slug:    "htmx",
		Title:   "htmx",
		Summary: "Fetch HTML and swap it into the page, from typed attributes.",
		Icon:    AddonIcon("htmx"),
		Content: htmxPage,
	})
}

func htmxPage() IsComponent {
	return Content(
		Headline("htmx"),
		Lead("htmx fetches HTML when something happens on the page, a click or a form submission, and swaps it into an element. The addon loads htmx and writes every one of its attributes from typed Go."),

		Subheading("Install"),
		Paragraph("HtmxAddon loads htmx on every page, checked against its integrity hash, with a small extension of gomix's for what the builder writes and htmx has no attribute for:"),
		CodeListing(htmxInstallSnippet),
		Paragraph("It records HtmxAddonName on the app, so app.IsAddonActivated(HtmxAddonName) tells your own code whether htmx is there."),
		Note("Every page of this site has htmx already: the router loads it, and the examples below use it."),

		Subheading("The builder"),
		Paragraph("Htmx takes an element and returns a builder; each method writes one attribute and returns the builder, so calls chain. Options with a fixed set of values have one method per value: SwapOuterHTML() is Swap(HtmxSwapOuterHTML), TriggerRevealed() is Trigger(HtmxRevealed)."),
		Paragraph("The builder keeps the swap, trigger, sync and request settings it has written, so their methods add up: SwapBeforeEnd().IgnoreTitle() writes hx-swap=\"beforeend ignoreTitle:true\". A second Htmx call on the same element starts again from nothing for those four attributes."),
		Paragraph("An attribute applies to its own element. Inherited makes every attribute written after it apply to the element's descendants as well, as hx-target:inherited: a list can give each of its buttons one target and swap, or a navigation boost every link inside. Requests, triggers, Validate and connections stay the element's own."),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "contactList")),

		Subheading("Requests"),
		Paragraph("A request method names the address and the HTTP method. The element sends it on its natural event: a click for most elements, change for fields, submit for forms."),
		htmxRequestTable(),
		Paragraph("This site is static, so no server answers requests: every example on this page fetches another page of the site and keeps one part of it with Select. IgnoreTitle keeps the fetched page's title out of this one."),
		Example("Fetch part of another page", htmxFetch),
		Paragraph("The fetched page carries its own stylesheet, which htmx leaves out; only the element arrives. It is styled by a recipe whose CSS this page already has, which is why it looks right here."),
		pageLinks(pageLink{"Open the fetched page", htmxGreetingPath}),

		Subheading("Targets"),
		Paragraph("Target, Indicator, Include, Disable, SyncWith and a trigger's From take a selector: a CSS selector as a string, or one of htmx's relative selectors."),
		htmxSelectorTable(),
		htmxTargetTable(),

		Subheading("Swapping"),
		Paragraph("Swap chooses where the response goes relative to the target."),
		htmxSwapStyleTable(),
		Example("Swap styles", htmxSwapStyles),
		Paragraph("SwapDelete removes the target whatever the response is. Here each button targets the closest list item, so it removes its own card:"),
		Example("Delete the closest item", htmxDelete),
		Paragraph("Modifiers add to the swap style:"),
		htmxSwapModifierTable(),

		Subheading("Triggers"),
		Paragraph("Trigger replaces the element's natural event with another; each event has its shortcut. TriggerWith takes one or more trigger specifications, made with HtmxOn and an event, or HtmxEvery and an interval for polling, each with modifiers."),
		htmxEventTable(),
		htmxTriggerModifierTable(),
		Example("Load once, on hover", htmxHover),
		Example("Load after typing pauses", htmxTyping),

		Subheading("Confirmation and feedback"),
		htmxFeedbackTable(),
		Paragraph("An element with the htmx-indicator class shows only while its request runs. This example asks first, then disables its button and shows the indicator for as long as the request runs, a blink here, where the page comes from the same static host. SwapDelay then waits a second before the greeting goes in:"),
		Example("Confirm, disable and indicate", htmxFeedback),

		Subheading("Parameters and request settings"),
		Paragraph("A request sends the element's value, or a form's fields, and these attributes change what else goes with it. The examples from here on need a server to answer, so they are shown as code."),
		htmxParameterTable(),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "voteButton")),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "uploadForm")),

		Subheading("Forms, rows and searches"),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "subscribeForm")),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "contactRow")),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "activeSearch")),

		Subheading("Polling and infinite scroll"),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "newsTicker")),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "nextPage")),

		Subheading("History and boosting"),
		htmxHistoryTable(),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "boostedNavigation")),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "tabLink")),
		Note("A boosted link swaps in the body of the page it fetches, without that page's head. gomix pages carry their CSS in the head, so boost links only between pages whose styles the first page already has."),

		Subheading("Synchronizing requests"),
		Paragraph("SyncWith names the element whose requests this one is ordered with; Sync and its shortcuts choose what happens when they overlap."),
		htmxSyncTable(),

		Subheading("Processing and inheritance"),
		htmxProcessingTable(),
		Paragraph("hx-on, which runs JavaScript on an event, has no method: write behaviour with Alpine.js or hyperscript instead, which keep it out of Go strings."),

		Subheading("Fragments on a server"),
		Paragraph("When your app runs as a server, answer htmx with a fragment: FragmentAt serves a component on its own, without the page around it, and FragmentComponent builds it from the request."),
		CodeListing(htmxFragmentSnippet),
		Paragraph("HtmxSourceID and HtmxTargetID read the ids of the element that sent the request and of the element its answer goes into, from the HX-Source and HX-Target headers htmx sends, which name an element with its tag, as button#save."),
		Paragraph("A fragment answers only requests that carry the HX-Request header, which htmx sends; others get a 404. A static build writes fragments too, each at its own path; one whose path has variables is written at the addresses FragmentStaticGenerationPath, or a typed route's GenerateFragments, lists."),
		Paragraph("A fragment brings its own styles. It is led by a style element with what its markup needs: the styles of the components it renders, in the page's cascade layers, and its utility styles. The theme's variables and the layer order are already on the page, so they are not sent again."),
		Paragraph("A fragment can update other parts of the page as well: an element marked with SwapOutOfBand replaces the element with its id, wherever it is."),
		CodeListing(SourceExcerpt(addonQuotedSources, "htmx_server_examples.go", "countBadge")),

		Subheading("Web sockets and event streams"),
		Paragraph("htmx's hx-ws extension keeps a web socket open instead of sending requests: the server sends HTML whenever it likes, which goes into the element that opened the socket, or its target, and each element of it marked SwapOutOfBand replaces the element of the page with its id. The hx-sse extension reads a stream of server-sent events: its unnamed messages go into the element that opened it, and the elements inside swap in the named events SwapOnServerEvent lists, or send their requests when they come. HtmxExtensionAddon loads both, and the app's WebSocket and ServerSentEvents serve them, sending components as their markup."),
		htmxSocketTable(),
		pageLinks(
			pageLink{"Guide: WebSockets", "/guides/websockets"},
			pageLink{"Guide: Server-sent events", "/guides/server-sent-events"},
			pageLink{"Guide: htmx fragments", "/guides/htmx"},
			pageLink{"Tutorial: a dashboard that refreshes a panel with a fragment", "/tutorials/dashboard"},
		),
	)
}
