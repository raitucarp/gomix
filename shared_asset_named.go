package gomix

import "github.com/raitucarp/gomix/internal/generatedname"

// shareNamed shares a page's file once its generated names are numbered.
// A file without generated names reads the same on every page, so it is
// minified and hashed once; a file with them differs from page to page,
// so it is shared on its own instead of growing the cache page by page.
func shareNamed(kind assetKind, contents string, names *generatedname.PageNumbering) string {
	numbered := names.Rewrite(contents)
	if numbered == contents {
		return shareOnce(kind, contents)
	}
	return share(kind, numbered)
}
