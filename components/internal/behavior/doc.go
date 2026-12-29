// Package behavior holds the browser behaviours shared by gomix components.
//
// The behaviours are written in JavaScript, one file each under scripts/:
// stateful ones as Alpine data objects (scripts/data), stateless ones as
// Alpine magics (scripts/magic). Each file registers itself with Alpine.
// Go never writes behaviour code: it refers to a behaviour by a typed name
// and puts the directives that use it on elements, through the helpers
// here (RovingFocus, Collection, Anchor, Presence, Dismissable, FocusTrap,
// Controllable). Script bundles the files for the page.
//
// An element holds one x-data, so a component puts each stateful behaviour
// on its own part, e.g. Tabs keeps its value on the root and RovingFocus on
// the tab list.
package behavior
