package load_more

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The parts of a load-more end, each a class and data-part on its element.
const (
	partTrigger = "trigger"
	partStatus  = "status"
	partEnd     = "end"
)

// keyInfinite marks an end that loads as the reader reaches it.
const keyInfinite ui.VariantKey = "infinite"

// on turns keyInfinite on.
const on = "true"

// recipe is the load-more end's default look. Apps can extend it. While
// htmx fetches, the link dims.
var recipe = ui.NewRecipe("load-more",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.JustifyCenter(), styles.Py(3), styles.ListNone()),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.Px(4), styles.H(10), styles.RoundedMd(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
			styles.TextSm(), styles.FontMedium(), styles.NoUnderline(), styles.TransitionColors(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Px(2))),
			styles.In(styles.SelectorParam(".htmx-request"), styles.Opacity(value.Number(0.6)), styles.CursorProgress()),
		),
		ui.PartStyle(partStatus, styles.SrOnly()),
		ui.PartStyle(partEnd, styles.Flex(), styles.JustifyCenter(), styles.Py(3), styles.TextSm(), styles.TextColor(ui.TokenInkSoft), styles.ListNone()),
	),
	ui.RecipeVariant(keyInfinite, on),
)
