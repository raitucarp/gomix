package highlight

import (
	"github.com/alecthomas/chroma/v3"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// highlightPage highlights the code blocks under root and returns the CSS
// of the token types they use, or "" when the page has none.
func highlightPage(_ *theme.Theme, root *html.Node) string {
	chosen := current()
	used := map[chroma.TokenType]bool{}
	found := false
	plain := newPlainTokens(chosen)
	for block := range blocksIn(root) {
		found = true
		for tokenType := range highlightBlock(block, chosen, plain) {
			used[tokenType] = true
		}
	}
	if !found {
		return ""
	}
	return stylesheet(chosen, used)
}
