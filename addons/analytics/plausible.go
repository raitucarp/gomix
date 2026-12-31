package analytics

import "github.com/raitucarp/gomix/element"

// PlausibleProvider counts visits with Plausible, made with Plausible.
type PlausibleProvider struct {
	script       string
	afterConsent bool
	options      plausibleOptions
}

// plausibleOptions are the options of plausible.init, by their names
// there.
type plausibleOptions struct {
	Endpoint           string `json:"endpoint,omitempty"`
	HashBasedRouting   bool   `json:"hashBasedRouting,omitempty"`
	CaptureOnLocalhost bool   `json:"captureOnLocalhost,omitempty"`
	OutboundLinks      bool   `json:"outboundLinks,omitempty"`
	FileDownloads      bool   `json:"fileDownloads,omitempty"`
	FormSubmissions    bool   `json:"formSubmissions,omitempty"`
}

// Plausible counts visits with Plausible, a cookieless service: script is
// the address of the site's own script, which Plausible's installation
// page gives, such as https://plausible.io/js/pa-XXXXXXXX.js.
//
// Plausible keeps no cookie and stores nothing on the visitor's device,
// so it loads without asking unless AfterConsent says otherwise. It
// counts page views by itself, as the router moves between pages too, and
// skips visits from localhost unless CaptureOnLocalhost says otherwise.
func Plausible(script string) *PlausibleProvider {
	return &PlausibleProvider{script: script}
}

// Endpoint sends to another address than Plausible's, such as a proxy on
// the site's own domain or a server of your own.
func (plausible *PlausibleProvider) Endpoint(address string) *PlausibleProvider {
	plausible.options.Endpoint = address
	return plausible
}

// HashBasedRouting counts a change of the address's #fragment as a page
// view, for pages that route by fragment.
func (plausible *PlausibleProvider) HashBasedRouting() *PlausibleProvider {
	plausible.options.HashBasedRouting = true
	return plausible
}

// CaptureOnLocalhost counts visits to localhost too, such as to check the
// setup while developing.
func (plausible *PlausibleProvider) CaptureOnLocalhost() *PlausibleProvider {
	plausible.options.CaptureOnLocalhost = true
	return plausible
}

// OutboundLinks counts clicks on links to other sites, as the event
// "Outbound Link: Click".
func (plausible *PlausibleProvider) OutboundLinks() *PlausibleProvider {
	plausible.options.OutboundLinks = true
	return plausible
}

// FileDownloads counts clicks on links to files, such as PDFs and
// archives, as the event "File Download".
func (plausible *PlausibleProvider) FileDownloads() *PlausibleProvider {
	plausible.options.FileDownloads = true
	return plausible
}

// FormSubmissions counts every form sent.
func (plausible *PlausibleProvider) FormSubmissions() *PlausibleProvider {
	plausible.options.FormSubmissions = true
	return plausible
}

// AfterConsent waits for the visitor to allow it in the consent banner,
// for sites that read the European rules strictly.
func (plausible *PlausibleProvider) AfterConsent() *PlausibleProvider {
	plausible.afterConsent = true
	return plausible
}

func (plausible *PlausibleProvider) applyTo(chosen *configuration) {
	chosen.providers = append(chosen.providers, plausible)
}

func (plausible *PlausibleProvider) tag() *element.HtmlElement {
	return inertTag(kindPlausible, plausible.script, plausible.options, plausible.afterConsent)
}
