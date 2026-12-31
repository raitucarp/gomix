package analytics

import (
	"encoding/json"

	"github.com/raitucarp/gomix/element"
)

// provider is an analytics service the page sends page views and events
// to.
type provider interface {
	Setting
	// tag is the inert script element that names the provider for
	// analytics.js.
	tag() *element.HtmlElement
}

// providerKind names a provider for analytics.js.
type providerKind string

// The providers analytics.js knows.
const (
	kindPlausible       providerKind = "plausible"
	kindUmami           providerKind = "umami"
	kindGoogleAnalytics providerKind = "google-analytics"
	kindBeacon          providerKind = "beacon"
)

// inertTag is the tag of a provider of kind: a script the browser does
// not run, which analytics.js reads. source is the address of the
// provider's script, if it has one; options are written as JSON when
// there are any.
func inertTag(kind providerKind, source string, options any, afterConsent bool) *element.HtmlElement {
	tag := element.Script().Type(inertScriptType).Element()
	tag.AddAttribute(providerAttribute, string(kind))
	if source != "" {
		tag.AddAttribute(sourceAttribute, source)
	}
	if options != nil {
		written, _ := json.Marshal(options)
		if string(written) != "{}" {
			tag.AddAttribute(optionsAttribute, string(written))
		}
	}
	if afterConsent {
		tag.AddAttributeBool(afterConsentAttribute)
	}
	return tag
}
