package router

import (
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Attributes deferred.js reads, written here once and named there with
// the same words.
const (
	// deferredAttribute marks a region Deferred loads.
	deferredAttribute = "data-router-deferred"
	// failedAttribute marks the template that holds a region's failed
	// content.
	failedAttribute = "data-router-failed"
)

// DeferredContent is part of a page that loads after it, made with
// Deferred.
type DeferredContent struct {
	address  string
	pending  components.IsComponent
	failed   components.IsComponent
	triggers []*htmx.TriggerSpecification
	built    *element.HtmlElement
}

// Deferred is part of a page that loads after the page: a fragment at
// address, served with FragmentAt, which a static build writes too. Until
// it arrives the part shows Pending's content, and if it cannot load it
// shows Failed's. It loads as the page loads unless OnSight, OnIntent or
// TriggeredBy says otherwise.
//
// The part is a live region from the start, marked busy while it loads,
// so screen readers wait for the content and then read it. The content
// replaces Pending's in place, so the page keeps its scroll.
func Deferred(address string) *DeferredContent {
	return &DeferredContent{address: address}
}

// Pending is shown until the content arrives: a skeleton of its shape, or
// a button that asks for it.
func (deferred *DeferredContent) Pending(component components.IsComponent) *DeferredContent {
	deferred.pending = component
	return deferred
}

// Failed is shown when the content cannot load: the server answers with an
// error, or does not answer. It waits in an inert template until then.
func (deferred *DeferredContent) Failed(component components.IsComponent) *DeferredContent {
	deferred.failed = component
	return deferred
}

// OnLoad loads the content as soon as the page has loaded. It is the
// default.
func (deferred *DeferredContent) OnLoad() *DeferredContent {
	return deferred.TriggeredBy(htmx.On(htmx.Load))
}

// OnSight loads the content once the part scrolls into view, for content
// far down a page that many readers never reach.
func (deferred *DeferredContent) OnSight() *DeferredContent {
	return deferred.TriggeredBy(htmx.On(htmx.Intersect).Once())
}

// OnIntent loads the content once the reader reaches for it: the pointer
// comes onto the part, or focus or a touch comes into it. Give Pending
// something to focus, such as a button, so a keyboard reaches it too.
func (deferred *DeferredContent) OnIntent() *DeferredContent {
	return deferred.TriggeredBy(
		htmx.On(htmx.MouseEnter).Once(),
		htmx.On(htmx.FocusIn).Once(),
		htmx.On(htmx.TouchStart).Once(),
	)
}

// TriggeredBy loads the content on each of triggers, made with htmx.On or
// htmx.Every, in place of the default. Every polls, and loads it again
// at each interval.
func (deferred *DeferredContent) TriggeredBy(triggers ...*htmx.TriggerSpecification) *DeferredContent {
	deferred.triggers = append(deferred.triggers, triggers...)
	return deferred
}

// Element builds the part's region once.
func (deferred *DeferredContent) Element() *element.HtmlElement {
	if deferred.built != nil {
		return deferred.built
	}
	region := element.Div().Element()
	region.Aria("live", "polite")
	region.Aria("busy", "true")
	region.AddAttributeBool(deferredAttribute)
	if deferred.failed != nil {
		kept := element.Template(deferred.failed.Element())
		kept.Element().AddAttributeBool(failedAttribute)
		region.Children(kept)
	}
	if deferred.pending != nil {
		region.Children(deferred.pending.Element())
	}
	triggers := deferred.triggers
	if len(triggers) == 0 {
		triggers = []*htmx.TriggerSpecification{htmx.On(htmx.Load)}
	}
	htmx.Htmx(region).Get(deferred.address).Target(htmx.This).Swap(htmx.SwapInnerHTML).TriggerWith(triggers...)
	deferred.built = region
	return region
}

// Render writes the part's region.
func (deferred *DeferredContent) Render() string {
	return components.Render(deferred)
}
