package data_grid

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the data grid's default look. Apps can extend it. While htmx
// fetches the next state the grid dims, and it says it is busy.
var recipe = ui.NewRecipe("data-grid",
	ui.RecipeBase(
		ui.RootStyle(
			styles.Grid(), styles.Gap(3), styles.WFull(), styles.TransitionOpacity(),
			styles.Is(styles.SelectorParam(".htmx-request"), styles.Opacity(value.Number(0.6)), styles.CursorProgress()),
			styles.MotionReduce(styles.TransitionNone()),
		),
		ui.PartStyle(partFilters, styles.Flex(), styles.FlexWrap(), styles.ItemsEnd(), styles.Gap(3)),
		ui.PartStyle(partFooter, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(3)),
		ui.PartStyle(partStatus, styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partSortLink,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.TextColor(ui.TokenInk), styles.NoUnderline(), styles.Rounded(value.Px(2)),
			styles.Hover(styles.Underline()),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Px(2))),
		),
	),
)
