package gomix

import "strings"

// SiteAddress is where the site is published, such as
// "https://example.com". With it every page names its one address with a
// canonical link and describes itself for link previews, and the sitemap,
// the robots file and feeds can give whole addresses.
func SiteAddress(address string) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return WebScope, func(params ...any) {
			app.web.siteAddress = strings.TrimSuffix(address, "/")
		}
	}
}

// publishedPath is the path a page is published at: as a static site
// writes it, a folder holding index.html, so with a slash at the end
// unless it names a file.
func publishedPath(path string) string {
	if path == "" {
		return "/"
	}
	if strings.HasSuffix(path, "/") || strings.HasSuffix(path, ".html") {
		return path
	}
	return path + "/"
}

// absoluteAddress is the whole address of path on the site at site.
func absoluteAddress(site string, path string) string {
	if strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return site + path
}
