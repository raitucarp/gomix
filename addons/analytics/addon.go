package analytics

import (
	_ "embed"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// AddonName is the name the addon records on the app.
const AddonName = "Analytics"

// runtime loads the providers once the visitor's choices allow, asks for
// consent and sends page views and events.
//
//go:embed analytics.js
var runtime string

// Addon counts visits on every page with the providers given, in the
// order given, as the visitor's choices allow:
//
//	Web(
//		AnalyticsAddon(
//			AnalyticsPlausible("https://plausible.io/js/pa-XXXXXXXX.js").OutboundLinks(),
//			GoogleAnalytics("G-XXXXXXXXXX"),
//		),
//	)
//
// The server writes each provider as an inert tag, which the browser does
// not run; the addon's script loads it once the visitor's choices allow.
// Nothing loads for a visitor whose browser sends Global Privacy Control,
// or who refused in the consent banner, and a provider that waits for
// consent loads only once the visitor allowed it.
func Addon(settings ...Setting) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if app.IsAddonActivated(AddonName) {
				return
			}
			app.InstallAddon(AddonName)
			app.Apply(scope, gomix.Head(headTagsOf(configure(settings))...))
			app.Apply(scope, gomix.JavaScripts(runtime))
		}
	}
}

// OnThisPage counts visits on one page alone, with the providers given,
// as Addon does for every page. Put it anywhere in the page's content.
func OnThisPage(settings ...Setting) components.IsComponent {
	tags := tagsOf(configure(settings))
	holder := element.Div().Element()
	holder.Hidden()
	for _, tag := range tags {
		holder.Children(tag)
	}
	holder.Children(element.Script().Content(runtime))
	return components.Component(holder)
}
