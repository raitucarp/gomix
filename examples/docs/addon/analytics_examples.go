package addon

// The analytics page's own events and details.
const (
	analyticsJoinedWaitlist AnalyticsEventName    = "joined_waitlist"
	analyticsPlan           AnalyticsPropertyName = "plan"
	analyticsSpringLetter   AnalyticsSource       = "spring-newsletter"
)

// analyticsDemoEndpoint is where the demo's beacon would send, were it
// not a dry run.
const analyticsDemoEndpoint = "/addons/analytics/hit"

// analyticsDryRun counts this page alone, in a dry run that sends
// nothing: the log shows what each provider would be sent.
func analyticsDryRun() IsComponent {
	return Stack(
		AnalyticsOnThisPage(
			AnalyticsDryRun(),
			AnalyticsBeacon(analyticsDemoEndpoint).AfterConsent(),
		),
		AnalyticsConsentBanner(
			Text("Count this visit?"),
			Text("This example counts visits with the site's own server. It is a dry run: nothing leaves the page."),
		).Answers(Text("Allow"), Text("Refuse")).PlacementInline(),
		Wrap(
			Analytics(Button(Text("Start free trial"))).EventSignUp().Property(analyticsPlan, "team"),
			Analytics(Button(Text("Join the waitlist")).VariantOutline()).Event(analyticsJoinedWaitlist),
			Analytics(Button(Text("Privacy choices")).VariantPlain()).OpensConsentBanner(),
		).Gap(2),
		AnalyticsLog("What analytics sent"),
	).Gap(4)
}

// analyticsCampaignLinks links one page from three places of a newsletter,
// each telling the visit's campaign.
func analyticsCampaignLinks() IsComponent {
	spring := AnalyticsCampaign{Source: analyticsSpringLetter, Medium: AnalyticsMediumEmail, Name: "spring-sale"}
	header, footer := spring, spring
	header.Content = "header"
	footer.Content = "footer"
	return Stack(
		Link(Text("The spring sale")).Href(spring.Link("/addons/analytics/")),
		Link(Text("The spring sale, from the header")).Href(header.Link("/addons/analytics/")),
		Link(Text("The spring sale, from the footer")).Href(footer.Link("/addons/analytics/")),
	).Gap(2)
}
