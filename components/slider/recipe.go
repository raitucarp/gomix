package slider

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// enhanced selects parts once the behaviour script runs.
var enhanced = styles.SelectorParam("[data-enhanced]")

// inputFocused selects parts of a control whose native input has keyboard
// focus, so the drawn thumb of a single-value slider shows the ring.
var inputFocused = styles.SelectorParam(":has(> .gomix-slider__input:focus-visible)")

// edgeStart and edgeEnd select the parts of a mark at the start or the end
// of the track.
var (
	edgeStart = styles.SelectorParam(`[data-edge="start"]`)
	edgeEnd   = styles.SelectorParam(`[data-edge="end"]`)
)

// writingVertical turns a native range input upright, lowest value at the
// bottom. The styles package has no writing-mode utility yet.
var writingVertical = []styles.ApplyProp{styles.CSSProperty("writing-mode", "vertical-lr"), styles.CSSProperty("direction", "rtl")}

// sized gives a size its thumb side and track thickness, in pixels, and
// centres the thumb on its place along the track. The track stops half a
// thumb short of each end, so the thumb stays inside the slider at its
// lowest and highest values.
func sized(size Size, thumb float64, track float64) []ui.RecipeOption {
	half := value.Px(-thumb / 2)
	inset := value.Px(thumb / 2)
	return []ui.RecipeOption{
		ui.RecipeVariant(ui.KeySize, string(size), ui.PartStyle(partThumb, styles.WBy(value.Px(thumb)), styles.HValueBy(value.Px(thumb)))),
		ui.RecipeCompound(map[ui.VariantKey]string{ui.KeySize: string(size), ui.KeyOrientation: string(ui.OrientationHorizontal)},
			ui.PartStyle(partThumb, styles.MtBy(half), styles.MsBy(half)),
			ui.PartStyle(partTrack, styles.HValueBy(value.Px(track)), styles.MxBy(inset)),
			ui.PartStyle(partMarkerGroup, styles.InsetXBy(inset)),
			ui.PartStyle(partControl, styles.MinHBy(value.Px(thumb))),
		),
		ui.RecipeCompound(map[ui.VariantKey]string{ui.KeySize: string(size), ui.KeyOrientation: string(ui.OrientationVertical)},
			ui.PartStyle(partThumb, styles.MbBy(half), styles.MsBy(half)),
			ui.PartStyle(partTrack, styles.WBy(value.Px(track)), styles.MyBy(inset)),
			ui.PartStyle(partMarkerGroup, styles.InsetYBy(inset)),
			ui.PartStyle(partControl, styles.MinWBy(value.Px(thumb))),
		),
	}
}

// recipe is the slider's default look.
var recipe = ui.NewRecipe("slider", append([]ui.RecipeOption{
	ui.RecipeBase(
		// In forced-colours mode the range keeps the highlight colour, and the
		// thumb of a focused input draws an outline, as its shadow ring is dropped.
		ui.PartStyle(partRange, ui.ForcedColorsKeep(styles.BgColor(value.SystemHighlight))),
		ui.PartStyle(partThumb, styles.In(inputFocused, styles.ForcedColors(
			styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineColor(value.SystemHighlight), styles.OutlineOffset(value.Px(2)),
		))),
		ui.RootStyle(styles.Grid(), styles.Gap(2), styles.WFull(), styles.Data(styles.SelectorParam("disabled"), styles.Opacity(value.Number(0.6)))),
		ui.PartStyle(partHeader, styles.Flex(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partLabel, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partValueText, styles.TextColor(ui.TokenInkSoft), styles.TabularNums()),
		ui.PartStyle(partControl, styles.Relative(), styles.Flex(), styles.Gap(2), styles.Has(styles.SelectorParam("> .gomix-slider__marker-group"), styles.Mb(7))),
		ui.PartStyle(partInput,
			styles.M(0), styles.Accent(ui.TokenPaletteFill), styles.CursorPointer(),
			styles.Disabled(styles.CursorNotAllowed()),
		),
		ui.PartStyle(partTrack,
			styles.Relative(), styles.Grow(), roundedPill, styles.BgColor(ui.TokenSurfaceStrong),
			styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden()),
		),
		ui.PartStyle(partRange, styles.Absolute(), roundedPill, styles.BgColor(ui.TokenPaletteFill)),
		ui.PartStyle(partThumb,
			styles.Absolute(), circle, styles.Border(value.Px(2.0)), styles.ShadowSm(),
			styles.In(inputFocused, focusRing, focusRingColor),
			styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
		),
		ui.PartStyle(partMarkerGroup, styles.Absolute(), styles.PointerEventsNone()),
		ui.PartStyle(partMarker,
			styles.Absolute(), styles.Flex(), styles.ItemsCenter(), styles.Gap(1), styles.TextXs(), styles.TextColor(ui.TokenInkSoft),
			styles.Before(styles.Content(value.Literal(`""`)), styles.FlexNone(), styles.W(1), styles.H(1), circle, styles.BgColor(ui.TokenEdgeStrong)),
		),
		ui.PartStyle(partMarkerLabel, styles.WhitespaceNowrap(), styles.TabularNums()),
	),

	ui.RecipeVariant(keyMode, modeRange,
		ui.PartStyle(partControl, styles.FlexCol(), styles.In(enhanced, styles.FlexRow())),
		ui.PartStyle(partInput, styles.In(enhanced, styles.SrOnly(), styles.OverflowHidden())), // SrOnly alone emits overflow:overflow
		ui.PartStyle(partThumb, styles.CursorGrab(), styles.Data(styles.SelectorParam("dragging"), styles.CursorGrabbing())),
	),
	ui.RecipeVariant(keyMode, modeSingle,
		ui.PartStyle(partInput, styles.In(enhanced, styles.Absolute(), styles.Inset(0), styles.WFull(), styles.HFull(), styles.Opacity(value.Number(0)), styles.Z(1))),
	),

	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationHorizontal),
		ui.PartStyle(partControl, styles.ItemsCenter()),
		ui.PartStyle(partInput, styles.WFull()),
		ui.PartStyle(partRange, styles.InsetY(0)),
		ui.PartStyle(partThumb, styles.TopBy(value.Percent(50))),
		ui.PartStyle(partMarkerGroup, styles.TopBy(value.Percent(100)), styles.Mt(1)),
		ui.PartStyle(partMarker, styles.W(0), styles.FlexCol()),
		ui.PartStyle(partMarkerLabel, styles.In(edgeStart, styles.SelfStart()), styles.In(edgeEnd, styles.SelfEnd())),
	),
	ui.RecipeVariant(ui.KeyOrientation, string(ui.OrientationVertical),
		ui.RootStyle(styles.InlineGrid(), styles.WAuto(), styles.JustifyItemsCenter()),
		ui.PartStyle(partControl, styles.H(48), styles.JustifyCenter(), styles.Has(styles.SelectorParam("> .gomix-slider__marker-group"), styles.Mb(0), styles.Me(12))),
		ui.PartStyle(partInput, append(writingVertical, styles.HFull())...),
		ui.PartStyle(partRange, styles.InsetX(0)),
		ui.PartStyle(partThumb, styles.StartBy(value.Percent(50))),
		ui.PartStyle(partMarkerGroup, styles.StartBy(value.Percent(100)), styles.Ms(2)),
		ui.PartStyle(partMarker, styles.H(0)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.PartStyle(partThumb, styles.BgColor(ui.TokenSurface), styles.BorderColor(ui.TokenPaletteFill)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Solid),
		ui.PartStyle(partThumb, styles.BgColor(ui.TokenPaletteFill), styles.BorderColor(ui.TokenSurface)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Outline)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
},
	append(append(sized(SizeSm, 16, 4), sized(SizeMd, 20, 6)...), sized(SizeLg, 24, 8)...)...)...,
)
