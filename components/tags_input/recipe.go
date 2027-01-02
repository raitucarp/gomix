package tags_input

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenUntilScripted keeps a part that needs the behaviour script hidden
// while it carries the hidden attribute, which the script removes.
var hiddenUntilScripted = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// focusedControl is the control while its text box has focus.
var focusedControl = styles.SelectorParam(":focus-within")

// invalidControl and focusedInvalidControl are the control of an invalid
// tags input, spelled out so they outrank the plain and focused looks.
var (
	invalidControl        = styles.SelectorParam(".gomix-tags-input[data-invalid] > *")
	focusedInvalidControl = styles.SelectorParam(".gomix-tags-input[data-invalid] > :focus-within")
)

// recipe is the tags input's default look.
var recipe = ui.NewRecipe("tags-input",
	ui.RecipeBase(
		ui.RootStyle(styles.Grid(), styles.WFull(), styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.5)))),
		ui.PartStyle(partControl,
			styles.Flex(), styles.FlexWrap(), styles.ItemsCenter(), styles.Gap(1), styles.WFull(), styles.MinW(0),
			styles.RoundedMd(), styles.CursorText(), styles.TransitionColors(),
			styles.In(styles.SelectorParam("[data-disabled]"), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partItem,
			styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.MaxWFull(), styles.RoundedSm(),
			styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.TextColor(ui.TokenPaletteInk), styles.FontMedium(),
			styles.Data(styles.SelectorParam("highlighted"), styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
		),
		ui.PartStyle(partItemText, styles.Truncate()),
		ui.PartStyle(partItemValue, styles.Hidden()),
		ui.PartStyle(partDeleteTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.RoundedSm(),
			styles.BgTransparent(), styles.Border(value.Number(0)), styles.P(0), styles.TextColor(value.Literal("inherit")),
			styles.Opacity(value.Number(0.7)), styles.CursorPointer(),
			styles.Hover(styles.Opacity(value.Number(1))),
			styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
			hiddenUntilScripted,
		),
		ui.PartStyle(partInput,
			styles.Grow(), styles.MinW(20), styles.AppearanceNone(), styles.BgTransparent(), styles.Border(value.Number(0)), styles.P(0),
			styles.TextColor(ui.TokenInk), styles.OutlineNone(),
			styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
			styles.Disabled(styles.CursorNotAllowed()),
		),
		ui.PartStyle(partItemTemplate, styles.Hidden()),
		ui.PartStyle(partLiveRegion, styles.SrOnly(), styles.OverflowHidden()), // SrOnly alone emits overflow:overflow
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partControl, styles.MinH(8), styles.Px(1), styles.Py(1), styles.TextXs()),
		ui.PartStyle(partItem, styles.H(5), styles.Px(1), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partControl, styles.MinH(9), styles.Px(2), styles.Py(1), styles.TextSm()),
		ui.PartStyle(partItem, styles.H(6), styles.Px(2), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partControl, styles.MinH(10), styles.Px(2), styles.Py(1), styles.TextSm()),
		ui.PartStyle(partItem, styles.H(6), styles.Px(2), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partControl, styles.MinH(11), styles.Px(3), styles.Py(2), styles.TextBase()),
		ui.PartStyle(partItem, styles.H(7), styles.Px(3), styles.TextSm()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partControl,
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface),
			styles.Is(focusedControl, styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			styles.Is(invalidControl, styles.BorderColor(ui.TokenEdgeError)),
			styles.Is(focusedInvalidControl, styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.PartStyle(partControl,
			styles.Border(), styles.BorderTransparent(), styles.BgColor(ui.TokenSurfaceTint),
			styles.Is(focusedControl, styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			styles.Is(invalidControl, styles.BorderColor(ui.TokenEdgeError)),
			styles.Is(focusedInvalidControl, styles.BorderColor(ui.TokenEdgeError), focusRing, errorRingColor),
		),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Flushed),
		ui.PartStyle(partControl,
			styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Ps(0),
			styles.Is(focusedControl, styles.BorderColor(ui.TokenPaletteHalo)),
			styles.Is(invalidControl, styles.BorderColor(ui.TokenEdgeError)),
		),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
