package chart

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/theme"
	"golang.org/x/net/html"
)

// chartPage loads Chart.js on a page that holds a chart, after its
// content, and returns the stylesheet that sizes charts. Other pages get
// nothing.
func chartPage(_ *theme.Theme, root *html.Node) string {
	if !components.Uses(root, chartAttribute) {
		return ""
	}
	components.AppendToPage(root,
		element.Script().Src(cdnUrl+loaded+"/dist/chart.umd.min.js"),
		element.Script().Content(drawScript),
	)
	return stylesheet
}
