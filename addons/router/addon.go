package router

import (
	_ "embed"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/element"
)

// AddonName is the name the addon records on the app.
const AddonName = "Router"

// script fetches the next page and swaps its outlets.
//
//go:embed router.js
var script string

// settleDeferred ends the loading of the parts Deferred loads.
//
//go:embed deferred.js
var settleDeferred string

// Addon adds the router to every page, and htmx with it, which loads the
// parts of a page that come later, made with Deferred, and handles their
// attributes after each swap.
func Addon(options ...Option) gomix.AppParam {
	return func(app *gomix.Application) (scope gomix.Scope, fn func(params ...any)) {
		return gomix.WebScope, func(params ...any) {
			if app.IsAddonActivated(AddonName) {
				return
			}
			app.InstallAddon(AddonName)
			if !app.IsAddonActivated(htmx.AddonName) {
				app.Apply(scope, htmx.Addon())
			}
			chosen := defaults()
			for _, option := range options {
				option(&chosen)
			}
			app.Apply(scope, gomix.Head(settingsOf(chosen)...))
			app.Apply(scope, gomix.JavaScripts(script, settleDeferred))
		}
	}
}

// settingsOf writes the settings as meta tags, where router.js reads them.
func settingsOf(chosen settings) []element.IsHeadElement {
	tags := []element.IsHeadElement{
		element.Meta().Name("gomix-router-preload").Content(string(chosen.preload)),
	}
	if chosen.transitions {
		tags = append(tags, element.Meta().Name("gomix-router-transitions").Content("on"))
	}
	return tags
}
