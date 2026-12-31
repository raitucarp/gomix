package analytics

import "time"

// Hit is what the first-party beacon sends for a page view or an event,
// as Receiver reads it. It holds nothing that names the visitor: no
// cookie, no address, no identifier.
type Hit struct {
	// Kind tells a page view from an event.
	Kind HitKind
	// Event is the event's name; empty for a page view.
	Event EventName
	// Properties are the event's details.
	Properties map[PropertyName]string
	// Path is the path of the page, without its query or fragment.
	Path string
	// Referrer is the address of the page on another site that linked to
	// this one; the browser often shortens it to the site alone. It is
	// empty for a visit from the site itself or from no page.
	Referrer string
	// Campaign is read from the page's address.
	Campaign Campaign
	// Language is the visitor's preferred language, such as en-GB.
	Language string
	// ScreenWidth is the width of the visitor's screen in CSS pixels,
	// which tells phones from desktops.
	ScreenWidth int
	// Received is when Receiver read the hit, by the server's clock.
	Received time.Time
}

// HitKind tells a page view from an event.
type HitKind string

// The kinds of hit.
const (
	HitPageView HitKind = "pageview"
	HitEvent    HitKind = "event"
)
