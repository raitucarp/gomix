package clipboard

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// copiedSelector matches an element inside a clipboard that has just
// copied its value.
const copiedSelector = ".gomix-clipboard[data-copied]"

// recipe is the clipboard's default look. Apps can extend it.
var recipe = ui.NewRecipe("clipboard",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.FlexCol(), styles.GapBy(value.Rem(0.375)), styles.MaxWFull()),
		ui.PartStyle(partLabel, styles.TextSm(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partControl, styles.Flex(), styles.ItemsCenter(), styles.Gap(2)),
		ui.PartStyle(partInput,
			styles.FlexAuto(), styles.MinW(0), styles.WFull(), styles.RoundedMd(), styles.Border(), styles.BorderColor(ui.TokenEdge),
			styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk), styles.FontMono(),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo), styles.BorderColor(ui.TokenPaletteHalo)),
		),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.SelfStart(), styles.Gap(2), styles.FlexNone(), styles.RoundedMd(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface), styles.TextColor(ui.TokenInk),
			styles.FontMedium(), styles.CursorPointer(), styles.TransitionColors(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo)),
			styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
			styles.In(styles.SelectorParam(copiedSelector), styles.TextColor(ui.TokenPaletteInk), styles.BorderColor(ui.TokenPaletteEdge)),
		),
		ui.PartStyle(partIndicator,
			styles.InlineFlex(), styles.ItemsCenter(),
			styles.DirectChildren(styles.Is(styles.SelectorParam("[data-copied-content]"), styles.Hidden())),
			styles.In(styles.SelectorParam(copiedSelector),
				styles.DirectChildren(styles.Is(styles.SelectorParam("[data-copied-content]"), styles.InlineFlex())),
				styles.DirectChildren(styles.Is(styles.SelectorParam("[data-copy-content]"), styles.Hidden())),
			),
		),
		ui.PartStyle(partValueText, styles.FontMono(), styles.WrapBreakWord()),
		ui.PartStyle(partStatus, styles.SrOnly()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeXs),
		ui.PartStyle(partInput, styles.H(8), styles.Px(2), styles.TextXs()),
		ui.PartStyle(partTrigger, styles.H(8), styles.MinW(8), styles.Px(2), styles.TextXs()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partInput, styles.H(9), styles.PxBy(value.Rem(0.625)), styles.TextSm()),
		ui.PartStyle(partTrigger, styles.H(9), styles.MinW(9), styles.PxBy(value.Rem(0.625)), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partInput, styles.H(10), styles.Px(3), styles.TextSm()),
		ui.PartStyle(partTrigger, styles.H(10), styles.MinW(10), styles.Px(3), styles.TextSm()),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partInput, styles.H(11), styles.Px(4), styles.TextBase()),
		ui.PartStyle(partTrigger, styles.H(11), styles.MinW(11), styles.Px(4), styles.TextBase()),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
