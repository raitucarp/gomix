package gomix

import (
	"path"
	"strings"

	"github.com/raitucarp/gomix/element"
)

// Head adds elements to the head of every page, after its title, such as a
// link to a feed or a meta tag the typed parameters below do not cover.
func Head(elements ...element.IsHeadElement) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.headElements = append(app.web.headElements, elements...)
		}
	}
}

// PageHead adds elements to the head of one page, after those Head adds
// to every page. Give it to PageAt.
func PageHead(elements ...element.IsHeadElement) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.addHeadElements(elements...)
			}
		}
	}
}

// Favicon links the icon browsers show for every page, in tabs and
// bookmarks: an .svg, .png or .ico file the app serves, such as with
// Assets. Give several, such as an SVG and a PNG fallback, and the browser
// picks the one it supports.
//
//	Web(Assets(public), Favicon("/favicon.svg"), Favicon("/favicon.png"))
func Favicon(address string) AppParam {
	icon := element.Link().Rel(element.RelIcon).Href(address)
	if mediaType := iconMediaType(address); mediaType != "" {
		icon.Type(mediaType)
	}
	return Head(icon)
}

// AppleTouchIcon links the icon iPhones and iPads show when a reader adds
// the site to their home screen: a PNG, ideally 180 pixels square.
func AppleTouchIcon(address string) AppParam {
	return Head(element.Link().Rel(element.RelAppleTouchIcon).Href(address))
}

// BrowserColor sets the colour browsers tint their interface with around
// every page: light while the reader's system is light, dark while it is
// dark.
func BrowserColor(light string, dark string) AppParam {
	return Head(
		element.Meta().Name(element.MetaNameThemeColor).Content(light).Media("(prefers-color-scheme: light)"),
		element.Meta().Name(element.MetaNameThemeColor).Content(dark).Media("(prefers-color-scheme: dark)"),
	)
}

// Description describes every page for search engines and link previews,
// unless the page describes itself with PageDescription.
func Description(text string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.description = text
		}
	}
}

// PageDescription describes one page for search engines and link
// previews. Give it to PageAt.
func PageDescription(text string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.description = text
			}
		}
	}
}

// headCopy is a copy of a head element, for one page.
type headCopy struct{ element *element.HtmlElement }

func (entry headCopy) InsideHead()                   {}
func (entry headCopy) Element() *element.HtmlElement { return entry.element }

// pageOf returns the page a page parameter is applied to.
func pageOf(params []any) (*Page, bool) {
	if len(params) == 0 {
		return nil, false
	}
	page, ok := params[0].(*Page)
	return page, ok
}

// iconMediaType is the media type of an icon file, by its extension, or ""
// when the extension is not an icon format browsers agree on.
func iconMediaType(address string) element.MediaType {
	switch strings.ToLower(path.Ext(strings.SplitN(address, "?", 2)[0])) {
	case ".svg":
		return element.MediaTypeSVG
	case ".png":
		return element.MediaTypePNG
	case ".ico":
		return element.MediaTypeIcon
	}
	return ""
}
