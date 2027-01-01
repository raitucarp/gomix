package analytics

// Attributes analytics.js reads, written here once and named there with
// the same words.
const (
	// eventAttribute holds the event a component sends.
	eventAttribute = "data-analytics-event"
	// propertiesAttribute holds the event's details, as a JSON object.
	propertiesAttribute = "data-analytics-properties"
	// bannerAttribute marks the consent banner.
	bannerAttribute = "data-analytics-consent-banner"
	// answerAttribute marks a banner button, with the answer it gives.
	answerAttribute = "data-analytics-consent-answer"
	// opensBannerAttribute marks a button that shows the banner again.
	opensBannerAttribute = "data-analytics-consent-open"
)

// Attributes of the tags the addon writes for analytics.js.
const (
	// settingsAttribute marks the script element that holds the page's
	// settings, as a JSON object.
	settingsAttribute = "data-analytics-settings"
	// providerAttribute marks a provider's tag, with the provider's kind.
	providerAttribute = "data-analytics-provider"
	// sourceAttribute holds the address of a provider's script, which
	// analytics.js loads once the visitor's choices allow.
	sourceAttribute = "data-analytics-source"
	// optionsAttribute holds a provider's options, as a JSON object.
	optionsAttribute = "data-analytics-options"
	// afterConsentAttribute marks a provider that waits for consent.
	afterConsentAttribute = "data-analytics-after-consent"
	// logAttribute marks a list analytics.js writes what it sends into.
	logAttribute = "data-analytics-log"
)

// Script types of the tags the addon writes. The browser runs neither:
// an inert tag waits for analytics.js, which loads the script it names.
const (
	inertScriptType    = "text/plain"
	settingsScriptType = "application/json"
)
