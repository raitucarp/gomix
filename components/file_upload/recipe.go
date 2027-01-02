package file_upload

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenWhileHidden keeps a part with the hidden attribute out of view,
// though the recipe gives it a display.
var hiddenWhileHidden = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// The states of the root the parts follow: enhanced by the script (the
// native input hides behind the drop area), its input focused (the parts
// that open the picker light up), disabled and invalid. The last two are
// spelled out so they outrank the hover and focus looks.
var (
	enhanced     = styles.SelectorParam("[data-enhanced]")
	inputFocused = styles.SelectorParam(":has(> .gomix-file-upload__input:focus-visible)")
	disabled     = styles.SelectorParam(".gomix-file-upload[data-disabled] > *")
	invalid      = styles.SelectorParam(".gomix-file-upload[data-invalid] > *")
)

// recipe is the file upload's default look.
var recipe = ui.NewRecipe("file-upload",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative(), styles.Grid(), styles.Gap(3), styles.WFull(), styles.TextSm()),
		ui.PartStyle(partInput,
			styles.MaxWFull(), styles.TextColor(ui.TokenInkSoft),
			styles.In(enhanced, styles.SrOnly(), styles.OverflowHidden()), // SrOnly alone emits overflow:overflow
		),
		ui.PartStyle(partLabel, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDropzone,
			styles.Flex(), styles.FlexCol(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.MinH(40), styles.Px(6), styles.Py(8),
			styles.Border(value.Px(2.0)), styles.BorderDashed(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(),
			styles.BgColor(ui.TokenSurface), styles.TextCenter(), styles.CursorPointer(), styles.TransitionColors(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceSoft)),
			styles.In(inputFocused, styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
			styles.Data(styles.SelectorParam("dragging"), styles.BorderColor(ui.TokenPaletteFill), styles.BgColor(ui.TokenPaletteSurfaceSoft)),
			styles.Is(invalid, styles.BorderColor(ui.TokenEdgeError)),
			styles.Is(disabled, styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed(), styles.Hover(styles.BgColor(ui.TokenSurface))),
		),
		ui.PartStyle(partDropzoneIcon, styles.Flex(), styles.TextColor(ui.TokenInkSoft), styles.Text2xl()),
		ui.PartStyle(partDropzoneText, styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partDropzoneHint, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(2), styles.H(9), styles.Px(3), styles.JustifySelfStart(),
			styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedMd(), styles.BgColor(ui.TokenSurface),
			styles.FontMedium(), styles.TextColor(ui.TokenInk), styles.CursorPointer(), styles.TransitionColors(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.In(inputFocused, focusRing, focusRingColor),
			styles.Is(disabled, styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
		),
		ui.PartStyle(partItemGroup, styles.Grid(), styles.Gap(2), styles.ListNone(), styles.M(0), styles.P(0), hiddenWhileHidden),
		ui.PartStyle(partItem,
			styles.Flex(), styles.ItemsCenter(), styles.Gap(3), styles.P(3), styles.MinW(0),
			styles.Border(), styles.BorderColor(ui.TokenEdgeFaint), styles.RoundedMd(), styles.BgColor(ui.TokenSurface),
		),
		ui.PartStyle(partItemPreview,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.W(10), styles.H(10),
			styles.RoundedSm(), styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInkSoft), styles.TextLg(), styles.OverflowHidden(),
		),
		ui.PartStyle(partItemPreviewIcon, styles.Flex(), styles.In(styles.SelectorParam("[data-image]"), styles.Hidden())),
		ui.PartStyle(partItemPreviewImage, styles.WFull(), styles.HFull(), styles.ObjectCover(), hiddenWhileHidden),
		ui.PartStyle(partItemText, styles.Grid(), styles.MinW(0), styles.Grow()),
		ui.PartStyle(partItemName, styles.Truncate(), styles.FontMedium(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partItemSizeText, styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partItemDeleteTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.W(8), styles.H(8),
			styles.RoundedSm(), styles.BgTransparent(), styles.Border(value.Number(0)), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
			styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
			hiddenWhileHidden,
		),
		ui.PartStyle(partClearTrigger,
			styles.JustifySelfStart(), styles.BgTransparent(), styles.Border(value.Number(0)), styles.P(0),
			styles.TextColor(ui.TokenInkSoft), styles.Underline(), styles.CursorPointer(),
			styles.Hover(styles.TextColor(ui.TokenInk)),
			styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
			styles.Disabled(styles.CursorNotAllowed(), styles.Opacity(value.Number(0.5))),
			hiddenWhileHidden,
		),
		ui.PartStyle(partItemTemplate, styles.Hidden()),
		ui.PartStyle(partLiveRegion, styles.SrOnly(), styles.OverflowHidden()),
		ui.PartStyle(partProgress, styles.WFull(), hiddenWhileHidden),
	),
)
