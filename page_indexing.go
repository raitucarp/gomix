package gomix

import "time"

// PageNoIndex keeps a page out of search results and out of the sitemap,
// as for a page that only repeats another. The missing page is kept out
// without it. Give it to PageAt.
func PageNoIndex() AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.noIndex = true
			}
		}
	}
}

// PageModified is when a page last changed in a way that matters to a
// reader. The sitemap gives it to search engines, which trust it only
// while it is true, and link previews read the page as an article, unless
// it is the home page, which stands for the site. Give it to PageAt.
func PageModified(modified time.Time) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return PageScope, func(params ...any) {
			if page, ok := pageOf(params); ok {
				page.modified = modified
			}
		}
	}
}

// indexed reports whether search engines may list the page.
func (page *Page) indexed() bool {
	return page.kind == pageNormal && !page.noIndex
}
