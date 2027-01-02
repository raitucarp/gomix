package live_chart

import (
	"time"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// RootComponent is a chart kept up to date.
type RootComponent struct {
	element *element.HtmlElement
	frame   *element.HtmlElement
}

// Root wraps chart, the first state of the chart the server will keep
// sending.
func Root(chart components.IsComponent) *RootComponent {
	pause := button.Root(element.Translation(messages.Messages.PauseLiveUpdates())).Type(button.TypeButton).VariantOutline().SizeXs().Element()
	recipe.Part(pause, partPause)
	pause.AddAttribute("aria-pressed", "false")
	pause.Hidden()
	toolbar := element.Div(pause).Element()
	recipe.Part(toolbar, partToolbar)

	frame := element.Div(chart).Element()
	recipe.Part(frame, partFrame)

	root := element.Div(toolbar, frame).Element()
	recipe.Part(root, ui.RootPart)
	root.RoleRegion()
	return &RootComponent{element: root, frame: frame}
}

// Poll asks address for the chart every interval and puts it in place of
// the last.
func (live *RootComponent) Poll(address string, interval time.Duration) *RootComponent {
	htmx.Htmx(live.frame).Get(address).TriggerWith(htmx.Every(interval)).SwapInnerHTML()
	return live
}

// Stream connects to the event stream at address and puts the chart each
// event sends in place of the last.
func (live *RootComponent) Stream(address string, event gomix.ServerEvent) *RootComponent {
	htmx.Htmx(live.element).ConnectEventStream(address)
	htmx.Htmx(live.frame).SwapOnServerEvent(event).SwapInnerHTML()
	return live
}

// Label names the chart's region.
func (live *RootComponent) Label(text string) *RootComponent {
	live.element.AddAttribute("aria-label", text)
	return live
}

// LabelTranslation names the chart's region with a phrase said in the
// page's language.
func (live *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	live.element.AriaLabelTranslation(phrase)
	return live
}

// Element returns the chart's element.
func (live *RootComponent) Element() *element.HtmlElement { return live.element }

// Component returns the chart for utility styles.
func (live *RootComponent) Component() *components.Comp { return &components.Comp{El: live.element} }
