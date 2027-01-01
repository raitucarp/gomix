package button

import "github.com/raitucarp/gomix/components"

// StartIcon puts an icon before the label: any icon of an icon module
// (LuSearch()) or a glyph (RenderGlyph(GlyphSearch)).
func (button *RootComponent) StartIcon(icon components.IsComponent) *RootComponent {
	button.startIcon = decorative(icon)
	button.render()
	return button
}

// EndIcon puts an icon after the label.
func (button *RootComponent) EndIcon(icon components.IsComponent) *RootComponent {
	button.endIcon = decorative(icon)
	button.render()
	return button
}

// decorative marks an icon as decoration of the button, hidden from
// assistive technology, since the label carries the meaning. A component
// with a recipe of its own keeps its styles.
func decorative(icon components.IsComponent) components.IsComponent {
	element := icon.Element()
	if element.GetAttribute("data-scope") == "" {
		recipe.Part(element, partIcon)
	}
	element.Aria("hidden", "true")
	return icon
}
