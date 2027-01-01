package analytics

import (
	"net/url"

	"github.com/raitucarp/gomix/element"
)

// googleTagAddress is where Google's tag is loaded from.
const googleTagAddress = "https://www.googletagmanager.com/gtag/js"

// GoogleAnalyticsProvider counts visits with Google Analytics 4, made
// with GoogleAnalytics.
type GoogleAnalyticsProvider struct {
	options googleAnalyticsOptions
}

// googleAnalyticsOptions are what analytics.js needs to start Google's
// tag.
type googleAnalyticsOptions struct {
	Identifier          string `json:"identifier"`
	AdvancedConsentMode bool   `json:"advancedConsentMode,omitempty"`
	UrlPassthrough      bool   `json:"urlPassthrough,omitempty"`
}

// GoogleAnalytics counts visits with Google Analytics 4: identifier is
// the measurement identifier of the site's data stream, such as
// G-XXXXXXXXXX.
//
// Google Analytics keeps cookies, so it always waits for the visitor to
// allow it in the consent banner. Google's consent mode starts with
// everything denied and grants analytics storage alone once the visitor
// allows it; advertising storage, user data and personalisation stay
// denied. It counts page views by itself, as the router moves between
// pages too, through enhanced measurement's history events.
func GoogleAnalytics(identifier string) *GoogleAnalyticsProvider {
	return &GoogleAnalyticsProvider{options: googleAnalyticsOptions{Identifier: identifier}}
}

// AdvancedConsentMode loads Google's tag before the visitor answers, with
// storage denied, so it sends pings without cookies that Google uses to
// model the visits it cannot count. A visitor who refuses, or whose
// browser sends Global Privacy Control, still loads nothing. Many
// European regulators hold that these pings need consent too.
func (google *GoogleAnalyticsProvider) AdvancedConsentMode() *GoogleAnalyticsProvider {
	google.options.AdvancedConsentMode = true
	return google
}

// UrlPassthrough carries the click identifiers of ads from page to page
// in the address while analytics storage is denied, so conversions are
// still counted without cookies.
func (google *GoogleAnalyticsProvider) UrlPassthrough() *GoogleAnalyticsProvider {
	google.options.UrlPassthrough = true
	return google
}

func (google *GoogleAnalyticsProvider) applyTo(chosen *configuration) {
	chosen.providers = append(chosen.providers, google)
}

func (google *GoogleAnalyticsProvider) tag() *element.HtmlElement {
	source := googleTagAddress + "?" + url.Values{"id": {google.options.Identifier}}.Encode()
	return inertTag(kindGoogleAnalytics, source, google.options, true)
}
