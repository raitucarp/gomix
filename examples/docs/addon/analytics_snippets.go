package addon

import _ "embed"

// The analytics page's code, shown but not run there: app setup, layouts
// and server code.
var (
	//go:embed snippets/analytics_install.txt
	analyticsInstallSnippet string
	//go:embed snippets/analytics_providers.txt
	analyticsProvidersSnippet string
	//go:embed snippets/analytics_consent.txt
	analyticsConsentSnippet string
	//go:embed snippets/analytics_events.txt
	analyticsEventsSnippet string
	//go:embed snippets/analytics_campaign.txt
	analyticsCampaignSnippet string
	//go:embed snippets/analytics_receiver.txt
	analyticsReceiverSnippet string
)
