package tabs

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a set of tabs: the element that holds the tab list and
// the panels, and which tab is selected.
type RootComponent struct {
	element  *element.HtmlElement
	list     *ListComponent
	contents []*ContentComponent
	options  tabsOptions
}

// Root renders tabs. The first tab that is not disabled is selected until
// DefaultValue chooses another.
func Root(list *ListComponent, contents ...*ContentComponent) *RootComponent {
	tabs := &RootComponent{element: element.Div().Element(), list: list, contents: contents}
	recipe.Part(tabs.element, ui.RootPart)
	behavior.Controllable(tabs.element, "value")
	tabs.element.Children(list.element)
	for _, content := range contents {
		tabs.element.Children(content.element)
	}
	for _, trigger := range list.triggers {
		if !trigger.disabled {
			tabs.options.Value = trigger.value
			break
		}
	}
	tabs.identify(baseID(list.triggers))
	tabs.update()
	return tabs
}

// baseID names the tabs' elements. It is derived from the tab values, so it
// is stable across renders; ID sets it when two tabs on a page share their
// values.
func baseID(triggers []*TriggerComponent) string {
	values := make([]string, len(triggers))
	for index, trigger := range triggers {
		values[index] = trigger.value
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(values, "\x00")))
	return "gomix-tabs-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// identify links each tab and its panel by id.
func (tabs *RootComponent) identify(base string) {
	for _, trigger := range tabs.list.triggers {
		trigger.element.AddAttribute("id", base+"-trigger-"+trigger.value)
		trigger.element.AriaControls(element.ElementIdentifier(base + "-content-" + trigger.value))
	}
	for _, content := range tabs.contents {
		content.element.AddAttribute("id", base+"-content-"+content.value)
		content.element.AriaLabelledBy(element.ElementIdentifier(base + "-trigger-" + content.value))
	}
}

// update renders the selected tab and its panel, and the behaviour's
// options, so the page is right before any script runs.
func (tabs *RootComponent) update() {
	for _, trigger := range tabs.list.triggers {
		selected := trigger.value == tabs.options.Value
		if selected {
			trigger.element.AriaSelected()
			trigger.element.AddAttributeBool("data-selected")
			trigger.element.AddAttribute("tabindex", "0")
		} else {
			trigger.element.AriaNotSelected()
			trigger.element.RemoveAttribute("data-selected")
			trigger.element.AddAttribute("tabindex", "-1")
		}
	}
	for _, content := range tabs.contents {
		if content.value == tabs.options.Value {
			content.element.RemoveAttribute("hidden")
			content.element.AddAttributeBool("data-selected")
		} else {
			content.element.AddAttributeBool("hidden")
			content.element.RemoveAttribute("data-selected")
		}
	}
	tabsData.Attach(tabs.element, tabs.options)
}

// DefaultValue selects the tab with the given value when the page loads.
func (tabs *RootComponent) DefaultValue(value string) *RootComponent {
	tabs.options.Value = value
	tabs.update()
	return tabs
}

// ManualActivation selects a tab only when it is pressed (Enter, Space or
// a click), not as soon as the arrow keys focus it. Use it when showing a
// panel is slow.
func (tabs *RootComponent) ManualActivation() *RootComponent {
	tabs.options.Manual = true
	tabs.update()
	return tabs
}

// Vertical stacks the tabs in a column beside the panels; the Up and Down
// arrow keys move between them.
func (tabs *RootComponent) Vertical() *RootComponent {
	recipe.Set(tabs.element, ui.KeyOrientation, string(ui.OrientationVertical))
	tabs.list.element.AriaOrientation(ui.OrientationVertical)
	behavior.RovingFocus(tabs.list.element, behavior.RovingOptions{Orientation: ui.OrientationVertical, NoTypeahead: true})
	return tabs
}

// Fitted makes the tabs share the full width of the list.
func (tabs *RootComponent) Fitted() *RootComponent {
	recipe.Set(tabs.element, keyFitted, "true")
	return tabs
}

// Scrollable lets the list scroll sideways when its tabs are wider than
// it, as on a phone, rather than widening the page. It shows no
// scrollbar: a tab cut off at the edge shows there is more, a swipe
// scrolls, and a tab the keyboard focuses scrolls into view. The tabs sit
// above the list's bottom line rather than over it, so scrolling clips
// none of them.
func (tabs *RootComponent) Scrollable() *RootComponent {
	recipe.Set(tabs.element, keyScrollable, "true")
	return tabs
}

// ID names the tabs' elements, which link each tab to its panel. Set it
// when two tabs on one page have the same tab values.
func (tabs *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	tabs.identify(string(string(id)))
	return tabs
}

// Variant sets the tabs' look.
func (tabs *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(tabs.element, ui.KeyVariant, string(variant))
	return tabs
}

// Size sets the tabs' size.
func (tabs *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(tabs.element, ui.KeySize, string(size))
	return tabs
}

// Palette sets the colours of the selected tab and the focus ring.
func (tabs *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(tabs.element, palette)
	return tabs
}

// Element returns the tabs' element.
func (tabs *RootComponent) Element() *element.HtmlElement { return tabs.element }

// Component returns the tabs for utility styles.
func (tabs *RootComponent) Component() *components.Comp { return &components.Comp{El: tabs.element} }
