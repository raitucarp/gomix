package load_more

import (
	"net/http"

	"github.com/raitucarp/gomix/addons/htmx"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// RootComponent is the end of a list that loads what comes next.
type RootComponent struct {
	element  *element.HtmlElement
	trigger  *element.HtmlElement
	status   *element.HtmlElement
	address  string
	infinite bool
}

// Root renders a "Load more" link to address, the next part of the list.
func Root(address string) *RootComponent {
	tag := element.Div().Element()
	recipe.Part(tag, ui.RootPart)

	trigger := element.A(element.Translation(messages.Messages.LoadMore())).Href(address).Element()
	recipe.Part(trigger, partTrigger)

	status := element.Span().Element()
	recipe.Part(status, partStatus)
	status.RoleStatus()
	status.AriaLive(element.AriaLivenessPolite)

	tag.Children(trigger, status)
	more := &RootComponent{element: tag, trigger: trigger, status: status, address: address}
	more.wire()
	return more
}

// Infinite loads the next part as soon as the reader scrolls to it, and
// keeps the link for keyboards and for pages without JavaScript.
func (more *RootComponent) Infinite() *RootComponent {
	more.infinite = true
	recipe.Set(more.element, keyInfinite, on)
	more.wire()
	return more
}

// Label replaces the link's "Load more".
func (more *RootComponent) Label(text string) *RootComponent {
	more.relabel(element.Text(text))
	return more
}

// LabelTranslation replaces the link's "Load more" with a phrase, said in
// the page's language.
func (more *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	more.relabel(element.Translation(phrase))
	return more
}

// Loaded announces that count items were just loaded, on the Root a
// server sends after them.
func (more *RootComponent) Loaded(count int) *RootComponent {
	more.status.Children(element.Translation(messages.Messages.RowsLoaded(count)))
	return more
}

// ListItem renders the end as a list item, to sit at the end of a list.
func (more *RootComponent) ListItem() *RootComponent {
	more.element.ChangeTagName("li")
	return more
}

// wire writes the htmx attributes: fetch the address and put the answer
// in place of the end, on a click, or also on reaching it when infinite.
func (more *RootComponent) wire() {
	triggers := []*htmx.TriggerSpecification{htmx.On(htmx.Click)}
	if more.infinite {
		triggers = append(triggers, htmx.On(htmx.Revealed))
	}
	htmx.Htmx(more).Get(more.address).Target(htmx.Closest("." + recipe.ClassOf(ui.RootPart))).SwapOuterHTML().
		Indicator(htmx.This).TriggerWith(triggers...)
}

// relabel replaces the link's text.
func (more *RootComponent) relabel(label *element.HtmlElement) {
	node := more.trigger.GetNode()
	for child := node.FirstChild; child != nil; child = node.FirstChild {
		node.RemoveChild(child)
	}
	more.trigger.Children(label)
}

// Element returns the end's element.
func (more *RootComponent) Element() *element.HtmlElement { return more.element }

// Component returns the end for utility styles.
func (more *RootComponent) Component() *components.Comp { return &components.Comp{El: more.element} }

// Requested reports whether request came from a Root through htmx, so the
// route can answer with the next items alone instead of a whole page.
func Requested(request *http.Request) bool {
	return request.Header.Get(requestHeader) == "true"
}

// requestHeader is the header htmx sends with every request it makes.
const requestHeader = "HX-Request"
