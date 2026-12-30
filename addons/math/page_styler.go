package math

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// mathPage loads KaTeX on a page that holds a formula, after its content,
// and returns the stylesheet that lays formulas out. Other pages get
// nothing.
func mathPage(_ *theme.Theme, root *html.Node) string {
	if !components.Uses(root, formulaAttribute) {
		return ""
	}
	components.AppendToPage(root,
		element.Link().Rel("stylesheet").Href(cdnUrl+loaded+"/dist/katex.min.css"),
		element.Script().Src(cdnUrl+loaded+"/dist/katex.min.js"),
		element.Script().Content(typesetScript),
	)
	return stylesheet
}
