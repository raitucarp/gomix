package gomix

import "strings"

// nameAddress is the address the page's generated names take their letters
// from: its path without its language's tag or a slash at its end, and its
// query. The copies of a page in other languages share their names, and
// so the stylesheets that hold them, while other pages share none.
func (page *Page) nameAddress() string {
	if page.request == nil || page.request.URL == nil {
		return ""
	}
	address := strings.TrimRight(withoutLanguage(page.request.URL.Path, page.languages), "/")
	if page.request.URL.RawQuery != "" {
		address += "?" + page.request.URL.RawQuery
	}
	return address
}
