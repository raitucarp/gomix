package gomix

import (
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/svg"
)

// pageMinifier minifies a rendered page in one pass: its markup and, inside
// it, the page stylesheet and its drawings. It is safe for concurrent use.
var pageMinifier = newPageMinifier()

func newPageMinifier() *minify.M {
	minifier := minify.New()
	minifier.AddFunc("text/css", css.Minify)
	minifier.AddFunc("text/html", html.Minify)
	// The html minifier leaves a drawing as it is unless it has one for
	// drawings too.
	minifier.AddFunc("image/svg+xml", svg.Minify)
	return minifier
}

// minifyPage returns the page markup minified, or as it is when it cannot be
// minified.
func minifyPage(markup string) string {
	minified, err := pageMinifier.String("text/html", markup)
	if err != nil {
		return markup
	}
	return minified
}
