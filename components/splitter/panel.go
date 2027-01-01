package splitter

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// PanelComponent is one of the areas a splitter divides.
type PanelComponent struct {
	id      string
	element *element.HtmlElement
	size    int // the default size, in percent; 0 shares what is left
	minimum int
	maximum int
}

// Panel renders a panel. Its id names it among the splitter's panels.
func Panel(id string, children ...components.IsComponent) *PanelComponent {
	panel := &PanelComponent{id: id, element: element.Div().Element(), maximum: 100}
	recipe.Part(panel.element, partPanel)
	panel.element.AddAttribute("data-id", id)
	for _, child := range children {
		panel.element.Children(child.Element())
	}
	return panel
}

// DefaultSize sets the panel's size when the page loads, in percent of
// the splitter. Panels without one share what the others leave.
func (panel *PanelComponent) DefaultSize(percent int) *PanelComponent {
	panel.size = percent
	return panel
}

// MinSize sets the smallest the panel can be made, in percent.
func (panel *PanelComponent) MinSize(percent int) *PanelComponent {
	panel.minimum = percent
	panel.element.AddAttribute("data-min-size", strconv.Itoa(percent))
	return panel
}

// MaxSize sets the largest the panel can be made, in percent.
func (panel *PanelComponent) MaxSize(percent int) *PanelComponent {
	panel.maximum = percent
	panel.element.AddAttribute("data-max-size", strconv.Itoa(percent))
	return panel
}

// Element returns the panel's element.
func (panel *PanelComponent) Element() *element.HtmlElement { return panel.element }
