package element

import (
	"slices"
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

// localize runs every localizer waiting in the tree under root, in
// document order, each in the language of its element, and removes their
// marks. An element a localizer before it took out of the tree is left
// alone, and marks a localizer leaves under its own element run after it.
func localize(root *html.Node, language i18n.Language) {
	waiting := marked(root)
	for len(waiting) > 0 {
		node := waiting[0]
		waiting = waiting[1:]
		if !within(node, root) {
			continue
		}
		for _, attribute := range slices.Clone(node.Attr) {
			name, found := strings.CutPrefix(attribute.Key, localizerAttributePrefix)
			if !found {
				continue
			}
			node.Attr = withoutAttribute(node.Attr, attribute.Key)
			localizers.RLock()
			run, registered := localizers.byName[Localizer(name)]
			localizers.RUnlock()
			if registered {
				run(&HtmlElement{node: node}, languageAt(node, language), attribute.Val)
			}
		}
		var inside []*html.Node
		for descendant := range node.Descendants() {
			if isMarked(descendant) {
				inside = append(inside, descendant)
			}
		}
		waiting = append(inside, waiting...)
	}
}

// marked lists the elements under root, root included, with a localizer
// waiting, in document order.
func marked(root *html.Node) []*html.Node {
	var found []*html.Node
	for node := range selfAndDescendants(root) {
		if isMarked(node) {
			found = append(found, node)
		}
	}
	return found
}

// isMarked reports whether a localizer waits on node.
func isMarked(node *html.Node) bool {
	if node.Type != html.ElementNode {
		return false
	}
	return slices.ContainsFunc(node.Attr, func(attribute html.Attribute) bool {
		return strings.HasPrefix(attribute.Key, localizerAttributePrefix)
	})
}

// within reports whether node is root or under it.
func within(node *html.Node, root *html.Node) bool {
	for ; node != nil; node = node.Parent {
		if node == root {
			return true
		}
	}
	return false
}
