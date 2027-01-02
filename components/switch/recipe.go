package switchcontrol

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the switch's default look. Apps can extend it.
var recipe = ui.NewRecipe("switch",
	ui.RecipeBase(
		// In forced-colours mode an on switch fills its track with the highlight
		// colour, and the thumb keeps a colour of its own on either track.
		ui.PartStyle(partControl, styles.Has(styles.SelectorParam(":checked"), ui.ForcedColorsKeep(
			styles.BgColor(value.SystemHighlight), styles.BorderColor(value.SystemHighlight),
		))),
		ui.PartStyle(partThumb, ui.ForcedColorsKeep(styles.BgColor(value.SystemCanvasText))),
		ui.PartStyle(partThumb, styles.In(styles.SelectorParam(".gomix-switch__control:has(> :checked)"), ui.ForcedColorsKeep(
			styles.BgColor(value.SystemHighlightText),
		))),
		ui.RootStyle(
			styles.Relative(), styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(2), styles.CursorPointer(), styles.SelectNone(), styles.AlignMiddle(),
			styles.Has(styles.SelectorParam(":disabled"), styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partControl,
			styles.Relative(), styles.InlineFlex(), styles.ItemsCenter(), styles.FlexNone(), styles.BoxContent(),
			styles.Rounded(value.Px(9999)), styles.Border(value.Px(2.0)), styles.BorderTransparent(), styles.BgColor(ui.TokenSurfaceStrong), styles.TransitionColors(),
			styles.Has(styles.SelectorParam(":focus-visible"), styles.OutlineSolid(), ui.OutlineWidth(2), styles.OutlineOffset(), styles.OutlineColor(ui.TokenPaletteHalo)),
			// The thumb sits at the start of the track and moves to its end,
			// which flips with the writing direction, while on.
			styles.JustifyStart(),
			styles.Has(styles.SelectorParam(":checked"), styles.BgColor(ui.TokenPaletteFill), styles.JustifyEnd()),
			styles.Has(styles.SelectorParam("[aria-invalid=true]"), styles.BorderColor(ui.TokenEdgeError)),
		),
		ui.PartStyle(partInput,
			styles.Absolute(), styles.Inset(0), styles.Z(1), styles.M(0), styles.WFull(), styles.HFull(), styles.AppearanceNone(), styles.Opacity(value.Number(0)), styles.CursorPointer(),
			styles.Disabled(styles.CursorNotAllowed()),
		),
		ui.PartStyle(partThumb,
			styles.Block(), styles.FlexNone(), styles.Rounded(value.Px(9999)), styles.BgColor(ui.TokenSurface), styles.ShadowSm(), styles.TransitionColors(),
		),
		ui.PartStyle(partLabel, styles.TextColor(ui.TokenInk)),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Solid)),
	ui.RecipeVariant(ui.KeyVariant, string(Raised),
		ui.PartStyle(partControl, styles.BgColor(ui.TokenSurfaceTint), styles.InsetShadowXs(), styles.Has(styles.SelectorParam(":checked"), styles.BgColor(ui.TokenPaletteSurfaceTint))),
		ui.PartStyle(partThumb, styles.ShadowMd(), styles.In(styles.SelectorParam(".gomix-switch__control:has(> :checked)"), styles.BgColor(ui.TokenPaletteFill))),
	),

	// The track is two thumbs wide.
	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.RootStyle(styles.Gap(1), styles.TextXs()),
		ui.PartStyle(partControl, styles.W(6), styles.H(3)),
		ui.PartStyle(partThumb, styles.W(3), styles.H(3)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partControl, styles.W(8), styles.H(4)),
		ui.PartStyle(partThumb, styles.W(4), styles.H(4)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.Gap(2), styles.TextSm()),
		ui.PartStyle(partControl, styles.W(10), styles.H(5)),
		ui.PartStyle(partThumb, styles.W(5), styles.H(5)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.Gap(3), styles.TextBase()),
		ui.PartStyle(partControl, styles.W(12), styles.H(6)),
		ui.PartStyle(partThumb, styles.W(6), styles.H(6)),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Solid)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
