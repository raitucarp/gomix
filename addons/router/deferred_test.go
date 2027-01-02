package router_test

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/addons/router"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

func mustContain(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

// A deferred part is a busy live region from the start, loads its address
// into itself as the page loads, and keeps its failed content inert.
func TestDeferredIsABusyLiveRegion(t *testing.T) {
	part := router.Deferred("/reviews/").
		Pending(element.P(element.Text("Loading reviews"))).
		Failed(element.P(element.Text("Reviews could not load.")))
	rendered := part.Render()
	mustContain(t, rendered,
		`aria-live="polite"`,
		`aria-busy="true"`,
		`data-router-deferred=""`,
		`hx-get="/reviews/"`,
		`hx-target="this"`,
		`hx-swap="innerHTML"`,
		`hx-trigger="load"`,
		`<template data-router-failed=""><p>Reviews could not load.</p></template><p>Loading reviews</p>`,
	)
	if part.Element() != part.Element() {
		t.Error("the region should be built once")
	}
}

// Each trigger loads the part when its words say.
func TestDeferredTriggers(t *testing.T) {
	for name, test := range map[string]struct {
		part    *router.DeferredContent
		trigger string
	}{
		"on load":   {router.Deferred("/a/").OnLoad(), `hx-trigger="load"`},
		"on sight":  {router.Deferred("/a/").OnSight(), `hx-trigger="intersect once"`},
		"on intent": {router.Deferred("/a/").OnIntent(), `hx-trigger="mouseenter once, focusin once, touchstart once"`},
		"polled":    {router.Deferred("/a/").TriggeredBy(htmx.On(htmx.Load), htmx.Every(30e9)), `hx-trigger="load, every 30s"`},
	} {
		t.Run(name, func(t *testing.T) {
			mustContain(t, test.part.Render(), test.trigger)
		})
	}
}

// A part with no pending or failed content is an empty busy region.
func TestDeferredWithNothingElse(t *testing.T) {
	rendered := router.Deferred("/a/").Render()
	if strings.Contains(rendered, "<template") {
		t.Errorf("no failed content means no template: %s", rendered)
	}
}

// The addon brings the script that settles deferred parts.
func TestAddonSettlesDeferredParts(t *testing.T) {
	page := generate(t, func() components.IsComponent { return router.Deferred("/a/") }, router.Addon())
	mustContain(t, page, "htmx:after:swap", "data-router-failed", "hx-get=/a/")
}
