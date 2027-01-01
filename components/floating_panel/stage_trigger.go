package floating_panel

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// StageTriggerComponent is a button that minimizes, maximizes or restores
// the panel.
type StageTriggerComponent struct {
	element *element.HtmlElement
}

// stageLooks are the glyph and label of each stage trigger.
var stageLooks = map[Stage]struct {
	glyph ui.GlyphName
	label i18n.Phrase
}{
	StageMinimized: {ui.GlyphMinus, messages.Messages.Minimize()},
	StageMaximized: {ui.GlyphMaximize, messages.Messages.Maximize()},
	StageDefault:   {ui.GlyphRestore, messages.Messages.Restore()},
}

// StageTrigger renders the button that moves the panel to stage. The
// trigger of the current stage hides; restore shows only while the panel
// is minimized or maximized.
func StageTrigger(stage Stage) *StageTriggerComponent {
	look := stageLooks[stage]
	element := element.Button(glyph.Render(look.glyph)).Type(element.ButtonTypeButton).Element()
	recipe.Part(element, partStageTrigger)
	element.AddAttribute("data-stage", string(stage))
	element.AriaTranslation("label", look.label)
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
func (trigger *StageTriggerComponent) Element() *element.HtmlElement { return trigger.element }
