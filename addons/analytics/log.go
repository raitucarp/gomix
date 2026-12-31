package analytics

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// Log lists each page view and event the page sends, and the visitor's
// answers, as they happen, newest last: a view of what analytics does,
// for developing a site or showing it, as with DryRun. label names the
// list for assistive technology, which reads each new line.
func Log(label string) components.IsComponent {
	list := element.Ol().Element()
	list.Role("log")
	list.Aria("label", label)
	list.AddAttributeBool(logAttribute)
	logRecipe.Part(list, partRoot)
	return components.Component(list)
}
