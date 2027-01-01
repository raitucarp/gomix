package addon

func init() {
	Register(DocumentationPage{
		Section: Addons,
		Order:   15,
		Slug:    "analytics",
		Title:   "Analytics",
		Summary: "Count visits with Plausible, Umami, Google Analytics or your own server, as visitors allow.",
		Icon:    AddonIcon("analytics"),
		Content: analyticsPage,
	})
}

func analyticsPage() IsComponent {
	return Content(
		Headline("Analytics"),
		Lead("The analytics addon counts visits with Plausible, Umami, Google Analytics 4 or a beacon to your own server, and loads each only as the visitor's choices allow. It marks the buttons, links and forms that count as events for every provider at once, and writes and reads the campaign parameters of links."),

		Subheading("Install"),
		Paragraph("AnalyticsAddon counts visits on every page with the providers given. It ships inside the gomix module, so there is nothing to add to go.mod: include addons/analytics in your alias file."),
		CodeListing(analyticsInstallSnippet),
		Paragraph("The server writes each provider as an inert tag, a script the browser does not run, and the addon's own script loads it once nothing stands in the way. AnalyticsOnThisPage does the same for one page alone, from the page's content."),

		Subheading("Providers"),
		Bullets(
			"AnalyticsPlausible takes the site's own script, from Plausible's installation page. OutboundLinks, FileDownloads and FormSubmissions count those clicks as events, Endpoint sends through a proxy, and CaptureOnLocalhost counts visits while you develop.",
			"AnalyticsUmami takes the tracker, hosted or your own, and the site's identifier. Domains counts only the published site, Tag compares two versions of a page, and ExcludeSearch and ExcludeHash count pages without their query or fragment.",
			"GoogleAnalytics takes the measurement identifier of a data stream. It always waits for consent, as the next part explains.",
			"AnalyticsBeacon sends to your own server, where AnalyticsReceiver reads each hit: no third party, no cookie and no script to load.",
		),
		CodeListing(analyticsProvidersSnippet),
		Paragraph("Plausible, Umami and Google Analytics count page views by themselves, also as the router moves between pages; the beacon counts them the same way, once per path."),

		Subheading("Privacy and consent"),
		Paragraph("Nothing loads before the addon's script has checked what the visitor chose:"),
		Bullets(
			"A browser that sends Global Privacy Control loads no provider, and shows no banner.",
			"A visitor who refused in the consent banner loads no provider, cookieless or not.",
			"Google Analytics keeps cookies, so it waits until the visitor allows it. Google's consent mode starts with everything denied and grants analytics storage alone; advertising storage, user data and personalisation stay denied.",
			"Plausible, Umami and the beacon keep no cookie and load at once. The French and British regulators let cookieless statistics run without asking when the visitor can object, which the banner and Global Privacy Control give them. AfterConsent makes any of them wait as well, for a stricter reading of the European rules.",
		),
		Paragraph("AnalyticsConsentBanner asks while a provider waits for an answer. It is a region at the foot of the window, not a dialog, so the page stays readable while it shows; its two answers are buttons of the same look, so refusing is as easy as allowing. The answer is kept for six months in a first-party cookie, which AnalyticsConsentOf reads on the server, and a button marked OpensConsentBanner asks again, so the visitor can change their mind at any time. Put both in the layout."),
		CodeListing(analyticsConsentSnippet),
		Paragraph("Do Not Track is respected only with AnalyticsRespectDoNotTrack: browsers no longer offer it and its standard was abandoned, while Global Privacy Control, its successor, is always respected."),
		Note("Whether a site needs consent depends on where its visitors are and what the providers do with the data. The addon's defaults suit cookieless statistics in Europe; check them with whoever answers for your site's privacy."),

		Subheading("Try it"),
		Paragraph("This example counts this page alone, with a beacon that waits for consent, in a dry run: AnalyticsDryRun loads no provider and sends nothing, and AnalyticsLog shows what would have been sent. Click a button before answering, then allow and click again. Privacy choices asks again."),
		Example("A dry run", analyticsDryRun),

		Subheading("Events"),
		Paragraph("Analytics takes a component and marks the event it sends: a button or a link sends it when clicked, a form when submitted. Property adds a detail, such as the plan a visitor chose; keep names, addresses and emails out. The event reaches every provider loaded: a goal in Plausible, an event in Umami and Google Analytics, a hit to the beacon."),
		CodeListing(analyticsEventsSnippet),
		Paragraph("The events Google Analytics recommends have their own methods, such as EventSignUp, EventGenerateLead and EventPurchase. Name your own once, as constants: lowercase words joined by underscores suit every provider."),

		Subheading("Campaign links"),
		Paragraph("AnalyticsCampaign says where a visit came from: its source, medium and campaign, with the term, content and the newer parameters of Google Analytics beside them. Link writes them into an address as UTM parameters, which every provider reads, and AnalyticsCampaignOf reads them back from a request. The mediums Google Analytics sorts into its channels are constants, such as AnalyticsMediumEmail and AnalyticsMediumCostPerClick."),
		CodeListing(analyticsCampaignSnippet),
		Example("One page, three links", analyticsCampaignLinks),
		Paragraph("Keep values lowercase: providers count Newsletter and newsletter as two sources."),

		Subheading("Your own server"),
		Paragraph("AnalyticsReceiver serves the address the beacon sends to. It reads each hit, the page's path, the referring site, the campaign, the visitor's language and screen width, and gives it to your function; nothing in it names the visitor."),
		CodeListing(analyticsReceiverSnippet),

		Subheading("Social cards"),
		Paragraph("Links shared on social networks and in chats show a card with the page's title, description and picture. gomix writes those tags for every page, and draws a picture for each with PageCards and the socialcard addon."),
		ExternalLink("Read the search engines guide", "/guides/search-engines"),
	)
}
