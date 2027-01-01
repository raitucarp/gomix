package splitter

import (
	"github.com/raitucarp/gomix/addons/alpinejs"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a splitter.
type RootComponent struct {
	element     *element.HtmlElement
	panels      []*PanelComponent
	triggers    []*ResizeTriggerComponent
	orientation behavior.Orientation
	step        int
}

// Root renders panels side by side, with the resize triggers between
// them. Children other than panels and triggers are rendered as given.
func Root(children ...components.IsComponent) *RootComponent {
	splitter := &RootComponent{element: element.Div().Element(), orientation: ui.OrientationHorizontal, step: 5}
	recipe.Part(splitter.element, ui.RootPart)
	for _, child := range children {
		switch part := child.(type) {
		case *PanelComponent:
			splitter.panels = append(splitter.panels, part)
		case *ResizeTriggerComponent:
			splitter.triggers = append(splitter.triggers, part)
		}
		splitter.element.Children(child.Element())
	}
	splitter.sizePanels()
	splitter.connectTriggers()
	splitter.attachBehaviour()
	return splitter
}

// sizePanels gives each panel its default size, sharing what the sized
// panels leave among the others, and lays it out by that size.
func (splitter *RootComponent) sizePanels() {
	taken, unsized := 0, 0
	for _, panel := range splitter.panels {
		if panel.size > 0 {
			taken += panel.size
		} else {
			unsized++
		}
	}
	for _, panel := range splitter.panels {
		if panel.size == 0 && unsized > 0 {
			panel.size = max(0, 100-taken) / unsized
		}
		panel.element.AddAttribute("data-size", strconv.Itoa(panel.size))
		panel.element.Style(styles.GrowNumber(panel.size))
	}
}

// connectTriggers names each panel and points each trigger at the panel
// before it, the one whose size it reports.
func (splitter *RootComponent) connectTriggers() {
	name := groupName(splitter.panels)
	for _, panel := range splitter.panels {
		panel.element.AddAttribute("id", name+"-"+panel.id)
	}
	for _, trigger := range splitter.triggers {
		before, after := splitter.neighbours(trigger)
		if before == nil || after == nil {
			continue
		}
		total := before.size + after.size
		trigger.element.Aria("controls", name+"-"+before.id)
		trigger.element.Aria("valuenow", strconv.Itoa(before.size))
		trigger.element.Aria("valuemin", strconv.Itoa(max(before.minimum, total-after.maximum)))
		trigger.element.Aria("valuemax", strconv.Itoa(min(before.maximum, total-after.minimum)))
	}
	splitter.orientTriggers()
}

// neighbours returns the panels directly before and after a trigger.
func (splitter *RootComponent) neighbours(trigger *ResizeTriggerComponent) (before *PanelComponent, after *PanelComponent) {
	node := trigger.element.GetNode()
	for _, panel := range splitter.panels {
		switch panel.element.GetNode() {
		case node.PrevSibling:
			before = panel
		case node.NextSibling:
			after = panel
		}
	}
	return before, after
}

// groupName names the splitter's panels, derived from their ids so it is
// stable across renders.
func groupName(panels []*PanelComponent) string {
	ids := make([]string, len(panels))
	for index, panel := range panels {
		ids[index] = panel.id
	}
	hash := fnv.New32a()
	hash.Write([]byte(strings.Join(ids, "\x00")))
	return "gomix-splitter-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// orientTriggers makes each trigger run across the panels: a vertical
// separator between panels side by side.
func (splitter *RootComponent) orientTriggers() {
	across := ui.OrientationVertical
	if splitter.orientation == ui.OrientationVertical {
		across = ui.OrientationHorizontal
	}
	for _, trigger := range splitter.triggers {
		trigger.element.Aria("orientation", string(across))
	}
}

// attachBehaviour gives the root the resizing behaviour, with the current
// options.
func (splitter *RootComponent) attachBehaviour() {
	alpinejs.Alpine(splitter.element).Data(splitterData.with(behaviourOptions{Orientation: splitter.orientation, Step: splitter.step}))
}

// Orientation lays the panels out side by side (the default) or stacked.
func (splitter *RootComponent) Orientation(orientation behavior.Orientation) *RootComponent {
	splitter.orientation = orientation
	recipe.Set(splitter.element, ui.KeyOrientation, string(orientation))
	splitter.orientTriggers()
	splitter.attachBehaviour()
	return splitter
}

// KeyboardStep sets how far one arrow key press moves a trigger, in
// percent of the splitter. The default is 5.
func (splitter *RootComponent) KeyboardStep(percent int) *RootComponent {
	splitter.step = percent
	splitter.attachBehaviour()
	return splitter
}

// Element returns the splitter's element.
func (splitter *RootComponent) Element() *element.HtmlElement { return splitter.element }

// Component returns the splitter for utility styles.
func (splitter *RootComponent) Component() *components.Comp {
	return &components.Comp{El: splitter.element}
}
