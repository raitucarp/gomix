package toggle

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a toggle.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a released toggle holding children: text, icons, or both.
// Icons (LuBold(), RenderGlyph(GlyphStar)) are decoration; a toggle showing
// only an icon needs a Label.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.Button().Type(element.ButtonTypeButton).Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		childElement := child.Element()
		if childElement.GetNode().Data == "svg" {
			recipe.Part(childElement, partIcon)
			childElement.Aria("hidden", "true")
		}
		element.Children(childElement)
	}
	toggle := &RootComponent{element: element}
	toggle.press(false)
	toggleBinding.Bind(element)
	behavior.Controllable(element, "pressed")
	return toggle
}

// DefaultPressed renders the toggle pressed.
func (toggle *RootComponent) DefaultPressed() *RootComponent {
	toggle.press(true)
	return toggle
}

// press sets the pressed state the page renders with.
func (toggle *RootComponent) press(pressed bool) {
	state := "false"
	if pressed {
		state = "true"
	}
	toggle.element.Aria("pressed", state)
	toggleData.Attach(toggle.element, toggleOptions{Pressed: pressed})
}

// Label names the toggle for assistive technology when it shows only an
// icon. The name must not change with the state: aria-pressed says it.
func (toggle *RootComponent) Label(text string) *RootComponent {
	toggle.element.Aria("label", text)
	return toggle
}

// Disabled keeps the toggle from being pressed or released.
func (toggle *RootComponent) Disabled() *RootComponent {
	toggle.element.AddAttributeBool("disabled")
	return toggle
}

// Variant sets the toggle's look.
func (toggle *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(toggle.element, ui.KeyVariant, string(variant))
	return toggle
}

// Size sets the toggle's size.
func (toggle *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(toggle.element, ui.KeySize, string(size))
	return toggle
}

// Palette sets the colours the toggle takes when pressed.
func (toggle *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(toggle.element, palette)
	return toggle
}

// Element returns the toggle's element.
func (toggle *RootComponent) Element() *element.HtmlElement { return toggle.element }

// Component returns the toggle for utility styles.
func (toggle *RootComponent) Component() *components.Comp {
	return &components.Comp{El: toggle.element}
}
