package analytics

import "github.com/raitucarp/gomix/element"

// BeaconProvider sends page views and events to the site's own server,
// made with Beacon.
type BeaconProvider struct {
	options      beaconOptions
	afterConsent bool
}

// beaconOptions are what analytics.js needs to send hits.
type beaconOptions struct {
	Endpoint string `json:"endpoint"`
}

// Beacon sends page views and events to the site's own server, at
// endpoint, where Receiver reads them: no third party, no cookie and no
// script to load. Each hit holds the page's path, the referring site,
// the campaign, the visitor's language and screen width, and nothing
// that names the visitor.
//
// It sends a page view as the page loads and each time the router moves
// to another page, and loads without asking unless AfterConsent says
// otherwise.
func Beacon(endpoint string) *BeaconProvider {
	return &BeaconProvider{options: beaconOptions{Endpoint: endpoint}}
}

// AfterConsent waits for the visitor to allow it in the consent banner.
func (beacon *BeaconProvider) AfterConsent() *BeaconProvider {
	beacon.afterConsent = true
	return beacon
}

func (beacon *BeaconProvider) applyTo(chosen *configuration) {
	chosen.providers = append(chosen.providers, beacon)
}

func (beacon *BeaconProvider) tag() *element.HtmlElement {
	return inertTag(kindBeacon, "", beacon.options, beacon.afterConsent)
}
