package scheduler

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// The parts of a scheduler, each a class and data-part on its element.
const (
	partToolbar     = "toolbar"
	partHeading     = "heading"
	partNavigation  = "navigation"
	partViews       = "views"
	partLink        = "link"
	partGrid        = "grid"
	partWeekday     = "weekday"
	partDay         = "day"
	partDayNumber   = "day-number"
	partEvents      = "events"
	partEvent       = "event"
	partEventTitle  = "event-title"
	partEventTime   = "event-time"
	partEventDetail = "event-detail"
	partMore        = "more"
	partEmpty       = "empty"
	partHiddenLabel = "hidden-label"
)

// The states a day or an event carries.
const (
	stateToday     = "data-today"
	stateOutside   = "data-outside-month"
	stateAllDay    = "data-all-day"
	stateContinued = "data-continued"
)

// keyView names the view a scheduler shows.
const keyView ui.VariantKey = "view"

// recipe is a scheduler's default look: a toolbar of links above a
// bordered grid of days, today ringed, days of other months dimmed and
// events as small coloured blocks. Apps can extend it.
var recipe = ui.NewRecipe("scheduler",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.Gap(4), styles.MinW(0)),
		ui.PartStyle(partToolbar, styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(3)),
		ui.PartStyle(partHeading, styles.M(0), styles.TextLg(), styles.FontSemibold(), styles.TextColor(ui.TokenInk), styles.MeAuto()),
		ui.PartStyle(partNavigation, styles.Flex(), styles.Gap(1)),
		ui.PartStyle(partViews, styles.Flex(), styles.Gap(1)),
		ui.PartStyle(partLink,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Px(3), styles.H(8), styles.RoundedMd(), styles.Border(),
			styles.BorderColor(ui.TokenEdge), styles.TextSm(), styles.TextColor(ui.TokenInk), styles.NoUnderline(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
			styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(ui.TokenPaletteHalo), styles.OutlineOffset(value.Px(2))),
			styles.Is(styles.SelectorParam(`[aria-current="page"]`), styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill), styles.BorderColor(ui.TokenPaletteFill)),
		),
		ui.PartStyle(partGrid, styles.WFull(), styles.BorderCollapse(), styles.TableFixed(), styles.Border(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partWeekday, styles.P(2), styles.TextXs(), styles.FontMedium(), styles.TextColor(ui.TokenInkSoft), styles.TextStart(), styles.BorderB(), styles.BorderColor(ui.TokenEdge)),
		ui.PartStyle(partDay,
			styles.AlignTop(), styles.P(1), styles.H(24), styles.Border(), styles.BorderColor(ui.TokenEdge),
			styles.Data(styles.SelectorParam("outside-month"), styles.BgColor(ui.TokenSurfaceSoft), styles.TextColor(ui.TokenInkSoft)),
		),
		ui.PartStyle(partDayNumber,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.MinW(6), styles.H(6), styles.RoundedFull(), styles.TextXs(),
			styles.In(styles.SelectorParam("[data-today]"), styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill), styles.FontSemibold()),
		),
		ui.PartStyle(partEvents, styles.Grid(), styles.Gap(1), styles.M(0), styles.P(0), styles.ListNone()),
		ui.PartStyle(partEvent,
			styles.Grid(), styles.Gap(0.5), styles.Px(1.5), styles.Py(0.5), styles.RoundedSm(), styles.TextXs(),
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk), styles.BorderS(value.Px(4)), styles.BorderColor(ui.TokenPaletteFill),
			styles.Data(styles.SelectorParam("continued"), styles.Opacity(value.Number(0.8))),
		),
		ui.PartStyle(partEventTitle, styles.FontMedium(), styles.Truncate(), styles.TextColor(ui.TokenPaletteInk)),
		ui.PartStyle(partEventTime, styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partEventDetail, styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partMore, styles.TextXs(), styles.TextColor(ui.TokenPaletteInk)),
		ui.PartStyle(partHiddenLabel, styles.SrOnly()),
		ui.PartStyle(partEmpty, styles.M(0), styles.Py(6), styles.TextCenter(), styles.TextSm(), styles.TextColor(ui.TokenInkSoft)),
	),
)
