// Package analytics counts visits to a gomix site with Plausible, Umami,
// Google Analytics 4 or a beacon to the site's own server, as the
// visitor's choices allow, and marks the buttons, links and forms that
// count as events.
//
//	Web(
//		AnalyticsAddon(
//			AnalyticsPlausible("https://plausible.io/js/pa-XXXXXXXX.js").OutboundLinks(),
//			GoogleAnalytics("G-XXXXXXXXXX"),
//		),
//	)
//
// The server writes every provider as an inert tag, and the addon's
// script loads it once nothing stands in the way:
//
//   - A browser that sends Global Privacy Control loads nothing.
//   - A visitor who refused in the consent banner loads nothing.
//   - Google Analytics keeps cookies, so it waits for consent; Plausible,
//     Umami and the beacon keep none and load at once, unless
//     AfterConsent makes them wait too.
//
// ConsentBanner asks while a provider waits for an answer, and keeps the
// answer for six months in a first-party cookie, which ConsentOf reads on
// the server. A button marked OpensConsentBanner asks again.
//
// Analytics marks what counts as an event, for every provider at once:
//
//	Analytics(Button(Text("Start free trial"))).Event(EventSignUp).Property(Plan, "team")
//
// Campaign writes and reads the UTM parameters of campaign links, and
// Receiver reads what Beacon sends.
package analytics

//gomix:alias Analytics

//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
