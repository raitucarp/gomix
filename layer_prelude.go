package gomix

import (
	_ "embed"
	"strconv"

	"github.com/raitucarp/gomix/components"
)

// utilityBase is the base rule the utility styles assume.
//
//go:embed utility_base.css
var utilityBase string

// layerPrelude starts a page stylesheet: it declares the cascade layer
// order, then imports the reset stylesheets into the reset layer. Both must
// precede every other rule.
func layerPrelude(resetStylesheets []string) string {
	css := components.LayerOrder
	for _, url := range resetStylesheets {
		css += "@import url(" + strconv.Quote(url) + ") layer(" + components.LayerReset + ");"
	}
	return css
}

// utilityBaseLayer puts the base the utility styles assume in the reset
// layer, so any other rule overrides it.
func utilityBaseLayer() string {
	return "@layer " + components.LayerReset + "{" + utilityBase + "}"
}
