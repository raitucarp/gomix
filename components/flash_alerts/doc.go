// Package flash_alerts shows the flash messages a request left for the
// next page the visitor sees, each once, as an Alert of its level: good
// news in green, warnings and failures announced at once.
//
//	Flash(page).Success("Your post is up.")
//
//	func layout(page *Page) IsComponent {
//		return Stack(siteHeader(page), FlashAlerts(page), Slot())
//	}
//
// Flash messages live in the session, so the app needs Sessions.
package flash_alerts
