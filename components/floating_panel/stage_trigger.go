package floating_panel

// StageTriggerComponent is a button that minimizes, maximizes or restores
// the panel.
type StageTriggerComponent struct {
	element *HtmlElement
}

// stageLooks are the glyph and label of each stage trigger.
var stageLooks = map[Stage]struct {
	glyph GlyphName
	label string
}{
	StageMinimized: {GlyphMinus, "Minimize"},
	StageMaximized: {GlyphMaximize, "Maximize"},
	StageDefault:   {GlyphRestore, "Restore"},
}

// StageTrigger renders the button that moves the panel to stage. The
// trigger of the current stage hides; restore shows only while the panel
// is minimized or maximized.
func StageTrigger(stage Stage) *StageTriggerComponent {
	look := stageLooks[stage]
	element := Button(GlyphRender(look.glyph)).Type(ButtonTypeButton).Element()
	recipe.Part(element, partStageTrigger)
	element.AddAttribute("data-stage", string(stage))
	element.Aria("label", look.label)
	if stage == StageDefault {
		element.AddAttributeBool("hidden")
	}
	return &StageTriggerComponent{element: element}
}

// Label sets what the button is called for assistive technology.
func (trigger *StageTriggerComponent) Label(label string) *StageTriggerComponent {
	trigger.element.Aria("label", label)
	return trigger
}

// Element returns the button's element.
func (trigger *StageTriggerComponent) Element() *HtmlElement { return trigger.element }
