package live_chart

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The parts of a live chart, each a class and data-part on its element.
const (
	partToolbar = "toolbar"
	partPause   = "pause"
	partFrame   = "frame"
)

// recipe is a live chart's default look: the pause button above the
// chart's end, and the chart dimmed a little while paused. Apps can
// extend it.
var recipe = ui.NewRecipe("live-chart",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(2), styles.MinW(0)),
		ui.PartStyle(partToolbar, styles.Flex(), styles.JustifyEnd()),
		ui.PartStyle(partFrame, styles.MinW(0), styles.TransitionOpacity(),
			styles.In(styles.SelectorParam("[data-paused]"), styles.Opacity(value.Number(0.75))),
		),
	),
)
