package element

import (
	"strings"
	"sync"

	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
)

// Localizer names a way of rendering an element again in the language of
// the page it ends up in, for what a phrase cannot say: a calendar whose
// weeks start on another day, a date field whose segments come in another
// order, a number written with other separators. A component registers
// its localizer once, with RegisterLocalizer, and attaches it to the
// elements it renders; a page runs it as it says its phrases.
type Localizer string

// localizerAttributePrefix starts the name of the attribute that waits on
// an element for its localizer to run: data-gomix-localize-calendar. Its
// value is the state the localizer renders from.
const localizerAttributePrefix = "data-gomix-localize-"

// Localize renders target again in language, from the state attached with
// it. It changes target in place: its attributes and the elements under
// it.
type Localize func(target *HtmlElement, language i18n.Language, state string)

// localizers are the registered localizers by name.
var localizers = struct {
	sync.RWMutex
	byName map[Localizer]Localize
}{byName: map[Localizer]Localize{}}

// RegisterLocalizer makes localize the way elements attached to localizer
// render in a page's language. A component calls it once, from init.
func RegisterLocalizer(localizer Localizer, localize Localize) {
	localizers.Lock()
	defer localizers.Unlock()
	localizers.byName[localizer] = localize
}

// Attach marks target to be rendered again in the language of the page,
// from state, which the localizer reads back.
func (localizer Localizer) Attach(target *HtmlElement, state string) {
	target.AddAttribute(localizerAttributePrefix+string(localizer), state)
}

// Detach leaves target as it is rendered, in whatever language the page
// has: for a component told which locale to use after all.
func (localizer Localizer) Detach(target *HtmlElement) {
	target.RemoveAttribute(localizerAttributePrefix + string(localizer))
}

// localize runs every localizer waiting in the tree under root, each in
// the language of its element, and removes their marks. It goes through
// the tree again after each run, since a localizer may replace what is
// under its element.
func localize(root *html.Node, language i18n.Language) {
	for {
		node, localizer, state, found := nextLocalization(root)
		if !found {
			return
		}
		node.Attr = withoutAttribute(node.Attr, localizerAttributePrefix+string(localizer))
		localizers.RLock()
		run, registered := localizers.byName[localizer]
		localizers.RUnlock()
		if registered {
			run(&HtmlElement{node: node}, languageAt(node, language), state)
		}
	}
}

// nextLocalization is the first element under root, in document order,
// with a localizer waiting, the localizer and its state.
func nextLocalization(root *html.Node) (*html.Node, Localizer, string, bool) {
	for node := range selfAndDescendants(root) {
		if node.Type != html.ElementNode {
			continue
		}
		for _, attribute := range node.Attr {
			if name, found := strings.CutPrefix(attribute.Key, localizerAttributePrefix); found {
				return node, Localizer(name), attribute.Val, true
			}
		}
	}
	return nil, "", "", false
}
