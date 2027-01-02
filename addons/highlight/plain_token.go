package highlight

import (
	"github.com/alecthomas/chroma/v3"
	"github.com/alecthomas/chroma/v3/styles"
)

// plainTokens tells which token types look like the code's plain text in
// both the light and the dark style: drawn in the style's ink, neither bold
// nor italic nor underlined. Such a token needs no span of its own. It
// remembers each answer, because a page asks about the same few types many
// times.
type plainTokens struct {
	light, dark *chroma.Style
	answers     map[chroma.TokenType]bool
}

// newPlainTokens answers for the styles chosen.
func newPlainTokens(chosen settings) *plainTokens {
	return &plainTokens{
		light:   styles.Get(string(chosen.light)),
		dark:    styles.Get(string(chosen.dark)),
		answers: map[chroma.TokenType]bool{},
	}
}

// plain reports whether tokenType looks like plain text in both styles.
func (p *plainTokens) plain(tokenType chroma.TokenType) bool {
	if tokenType == chroma.Text || tokenType == chroma.TextWhitespace {
		return true
	}
	answer, known := p.answers[tokenType]
	if !known {
		answer = looksPlain(p.light, tokenType) && looksPlain(p.dark, tokenType)
		p.answers[tokenType] = answer
	}
	return answer
}

// looksPlain reports whether style draws tokenType as it draws plain code,
// the way the stylesheet writes its rule: a colour that is unset or equal to
// the style's ink is inherited from the block.
func looksPlain(style *chroma.Style, tokenType chroma.TokenType) bool {
	entry := style.Get(tokenType)
	inheritsColour := !entry.Colour.IsSet() || entry.Colour == inkOf(style)
	return inheritsColour && entry.Bold != chroma.Yes && entry.Italic != chroma.Yes && entry.Underline != chroma.Yes
}
