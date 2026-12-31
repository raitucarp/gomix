package gomix

import (
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"golang.org/x/net/html"
)

// addressAttributes name the attributes whose values are paths in the
// site, separated by spaces, which a page in another language points at
// the same pages in its own. Links are; addons add their own.
var addressAttributes = struct {
	sync.RWMutex
	names []string
}{names: []string{"href"}}

// RegisterAddressAttribute names an attribute whose value lists paths in
// the site, separated by spaces, such as the addresses a router or htmx
// attribute follows, so that a page in another language points them at
// its own language as it does its links. An addon calls it once.
func RegisterAddressAttribute(name string) {
	addressAttributes.Lock()
	defer addressAttributes.Unlock()
	if !slices.Contains(addressAttributes.names, name) {
		addressAttributes.names = append(addressAttributes.names, name)
	}
}

// translate says every phrase in the tree in the language and, in any
// language but the default, points the site's paths at that language.
func translate(root *html.Node, language i18n.Language, languages []i18n.Language) {
	element.TranslateNode(root, language)
	if len(languages) == 0 || language == languages[0] {
		return
	}
	addressAttributes.RLock()
	names := addressAttributes.names
	addressAttributes.RUnlock()
	for node := range root.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		for index, attribute := range node.Attr {
			if !slices.Contains(names, attribute.Key) {
				continue
			}
			addresses := strings.Fields(attribute.Val)
			for position, address := range addresses {
				addresses[position] = localAddress(address, language, languages)
			}
			node.Attr[index].Val = strings.Join(addresses, " ")
		}
	}
}

// localAddress points a path in the site at the language: a path that
// starts with one slash and names no file, such as /guides/, and is not
// in a language already. Anything else, such as /feed.xml, #top or
// https://example.com, is left as it is.
func localAddress(address string, language i18n.Language, languages []i18n.Language) string {
	if !strings.HasPrefix(address, "/") || strings.HasPrefix(address, "//") {
		return address
	}
	route := address
	if cut := strings.IndexAny(route, "?#"); cut >= 0 {
		route = route[:cut]
	}
	if path.Ext(route) != "" && path.Ext(route) != ".html" {
		return address
	}
	if languageOf(route, languages) != languages[0] {
		return address
	}
	return languagePath(language, languages, address)
}
