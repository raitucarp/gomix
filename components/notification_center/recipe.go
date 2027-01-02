package notification_center

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The parts of a notification centre, each a class and data-part on its
// element.
const (
	partTriggerLabel = "trigger-label"
	partCount        = "count"
	partCountNumber  = "count-number"
	partCountPhrase  = "count-phrase"
	partList         = "list"
	partEmpty        = "empty"
	partStatus       = "status"
	partMarkAll      = "mark-all"
	partItem         = "item"
	partItemContent  = "item-content"
	partItemTitle    = "item-title"
	partItemTime     = "item-time"
	partItemAction   = "item-action"
)

// keyUnread marks a notification not read yet.
const keyUnread ui.VariantKey = "unread"

// on turns keyUnread on.
const on = "true"

// recipe is a notification centre's default look: the bell with a round
// count on its corner, and a list of notifications whose unread ones are
// marked with a dot and stronger titles. The "no notifications" text
// shows only while the list is empty. Apps can extend it.
var recipe = ui.NewRecipe("notification-center",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative(), styles.InlineBlock()),
		ui.PartStyle(partTriggerLabel, styles.SrOnly()),
		ui.PartStyle(partCount, styles.Absolute(), styles.Top(-1), styles.End(-1)),
		ui.PartStyle(partCountNumber,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.MinW(5), styles.H(5), styles.Px(1),
			styles.RoundedFull(), styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill), styles.TextXs(), styles.FontSemibold(),
		),
		ui.PartStyle(partCountPhrase, styles.SrOnly()),
		ui.PartStyle(partList, styles.Grid(), styles.Gap(1), styles.M(0), styles.P(0), styles.ListNone(), styles.MinW(72)),
		ui.PartStyle(partEmpty,
			styles.M(0), styles.Py(6), styles.TextCenter(), styles.TextSm(), styles.TextColor(ui.TokenInkSoft),
			styles.In(styles.SelectorParam(":has(.gomix-notification-center__item)"), styles.Hidden()),
		),
		ui.PartStyle(partStatus, styles.SrOnly()),
		ui.PartStyle(partMarkAll, styles.MsAuto()),
		ui.PartStyle(partItem, styles.Flex(), styles.ItemsStart(), styles.Gap(2), styles.P(2), styles.RoundedMd(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
		),
		ui.PartStyle(partItemContent, styles.Grid(), styles.Gap(1), styles.Grow(), styles.MinW(0), styles.TextSm(), styles.TextColor(ui.TokenInk), styles.NoUnderline(),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Px(2))),
		),
		ui.PartStyle(partItemTitle, styles.FontNormal(),
			styles.In(styles.SelectorParam(`[data-unread="true"]`), styles.FontSemibold()),
		),
		ui.PartStyle(partItemTime, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
	),
	ui.RecipeVariant(keyUnread, on),
)
