package inline_edit

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// hiddenWhileHidden keeps a part with the hidden attribute out of view,
// though the recipe gives it a display.
var hiddenWhileHidden = styles.Is(styles.SelectorParam("[hidden]"), styles.Hidden())

// fieldLook is the look the input and the textarea share.
var fieldLook = []styles.ApplyProp{
	styles.WFull(), styles.MinW(0), styles.AppearanceNone(), styles.RoundedSm(), styles.BgTransparent(),
	styles.Border(), styles.BorderTransparent(), styles.TextColor(ui.TokenInk), styles.OutlineNone(),
	styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
	styles.Focus(styles.BorderColor(ui.TokenPaletteHalo), focusRing, focusRingColor),
	ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError)),
	styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
	// FieldSizingContent writes its value to the cursor property, so the
	// declaration is spelled out until the utility is fixed.
	styles.In(styles.SelectorParam("[data-autoresize]"), styles.CSSProperty("field-sizing", "content"), styles.WAuto(), styles.MinW(8)),
	hiddenWhileHidden,
}

// triggerLook is the look of the edit, submit and cancel buttons.
var triggerLook = []styles.ApplyProp{
	styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.Gap(1), styles.FlexNone(), styles.Px(2),
	styles.RoundedSm(), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurface),
	styles.TextColor(ui.TokenInk), styles.FontMedium(), styles.CursorPointer(), styles.TransitionColors(),
	styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
	styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
	styles.Data(styles.SelectorParam("icon"), styles.Px(0)),
	styles.Disabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
	hiddenWhileHidden,
}

// recipe is the inline edit's default look.
var recipe = ui.NewRecipe("inline-edit",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.WFull()),
		ui.PartStyle(partPreview,
			styles.InlineBlock(), styles.Px(1), styles.RoundedSm(), styles.Border(), styles.BorderTransparent(), styles.CursorText(),
			styles.TextColor(ui.TokenInk), styles.TransitionColors(), styles.WhitespacePreWrap(), styles.WrapBreakWord(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint)),
			styles.FocusVisible(styles.OutlineNone(), focusRing, focusRingColor),
			styles.Data(styles.SelectorParam("placeholder-shown"), styles.TextColor(ui.TokenInkFaint)),
			styles.In(styles.SelectorParam("[data-disabled], [data-readonly]"), styles.CursorDefault(), styles.Hover(styles.BgTransparent())),
			styles.In(styles.SelectorParam("[data-disabled]"), styles.Opacity(value.Number(0.5))),
			hiddenWhileHidden,
		),
		ui.PartStyle(partInput, append(fieldLook, styles.Px(1))...),
		ui.PartStyle(partTextarea, append(fieldLook, styles.Px(1), styles.Py(1), styles.ResizeY())...),
		ui.PartStyle(partControl, styles.InlineFlex(), styles.ItemsCenter(), styles.Gap(1), styles.FlexNone()),
		ui.PartStyle(partEditTrigger, triggerLook...),
		ui.PartStyle(partSubmitTrigger, triggerLook...),
		ui.PartStyle(partCancelTrigger, triggerLook...),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.RootStyle(styles.TextSm()),
		ui.PartStyle(partPreview, styles.Py(1)), ui.PartStyle(partInput, styles.H(8)),
		ui.PartStyle(partEditTrigger, styles.H(8), styles.MinW(8)), ui.PartStyle(partSubmitTrigger, styles.H(8), styles.MinW(8)), ui.PartStyle(partCancelTrigger, styles.H(8), styles.MinW(8)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.RootStyle(styles.TextBase()),
		ui.PartStyle(partPreview, styles.Py(1)), ui.PartStyle(partInput, styles.H(9)),
		ui.PartStyle(partEditTrigger, styles.H(9), styles.MinW(9)), ui.PartStyle(partSubmitTrigger, styles.H(9), styles.MinW(9)), ui.PartStyle(partCancelTrigger, styles.H(9), styles.MinW(9)),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.RootStyle(styles.TextLg()),
		ui.PartStyle(partPreview, styles.Py(1)), ui.PartStyle(partInput, styles.H(10)),
		ui.PartStyle(partEditTrigger, styles.H(10), styles.MinW(10)), ui.PartStyle(partSubmitTrigger, styles.H(10), styles.MinW(10)), ui.PartStyle(partCancelTrigger, styles.H(10), styles.MinW(10)),
	),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
