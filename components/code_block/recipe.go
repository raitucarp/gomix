package code_block

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// focusRing outlines a focused part in the palette's focus colour. The
// outline keeps the browser's default width, since this package's Outline
// variant takes the name of the outline width utility.
var focusRing = styles.FocusVisible(styles.OutlineSolid(), styles.OutlineColor(ui.TokenPaletteHalo))

// recipe is the code block's default look. Token colours are semantic
// tokens, so the highlighting follows light and dark mode; highlighted
// lines take the palette's colours.
var recipe = ui.NewRecipe("code-block",
	ui.RecipeBase(
		ui.RootStyle(styles.Relative(), styles.OverflowHidden(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partHeader,
			styles.Flex(), styles.ItemsCenter(), styles.JustifyBetween(), styles.Gap(2), styles.Px(4), styles.Py(1), styles.MinH(10),
			styles.BorderB(), styles.BorderColor(ui.TokenEdge),
		),
		ui.PartStyle(partTitle, styles.FontMedium(), styles.TextColor(ui.TokenInkSoft), styles.Truncate()),
		ui.PartStyle(partCopyTrigger,
			styles.InlineFlex(), styles.ItemsCenter(), styles.JustifyCenter(), styles.FlexNone(), styles.W(7), styles.H(7), styles.MsAuto(),
			styles.RoundedMd(), styles.BgTransparent(), styles.TextColor(ui.TokenInkSoft), styles.CursorPointer(), styles.TransitionColors(),
			styles.Hover(styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInk)),
			focusRing,
			styles.Data(styles.SelectorParam("floating"), styles.Absolute(), styles.Top(2), styles.End(2), styles.Z(1), styles.BgColor(ui.TokenSurfaceCard)),
		),
		ui.PartStyle(partCopyIcon, styles.In(styles.SelectorParam("[data-copied]"), styles.Hidden())),
		ui.PartStyle(partCopiedIcon, styles.Hidden(), styles.TextColor(ui.TokenInkSuccess), styles.In(styles.SelectorParam("[data-copied]"), styles.Block())),
		// OverflowHidden repairs SrOnly, which sets overflow to an invalid value.
		ui.PartStyle(partCopyStatus, styles.SrOnly(), styles.OverflowHidden()),
		ui.PartStyle(partContent, styles.M(0), styles.Py(3), styles.OverflowXAuto(), styles.FontMono(), focusRing, styles.OutlineOffset(value.Literal("-2px"))),
		ui.PartStyle(partCode, styles.Grid(), styles.MinWBy(value.Percent(100)), styles.WBy(value.Literal("max-content")), styles.FontMono()),
		ui.PartStyle(partLine,
			styles.Px(4), styles.MinHBy(value.Literal("1lh")), styles.BorderS(value.Literal("2px")), styles.BorderTransparent(),
			styles.Has(styles.SelectorParam("> .gomix-code-block__inserted"), styles.BgColor(ui.TokenSurfaceSuccess)),
			styles.Has(styles.SelectorParam("> .gomix-code-block__deleted"), styles.BgColor(ui.TokenSurfaceError)),
			styles.Data(styles.SelectorParam("highlighted"), styles.BgColor(ui.TokenPaletteSurfaceSoft), styles.BorderColor(ui.TokenPaletteFill)),
			// Lines carry only their class, so they follow the wrap option of
			// the content around them.
			styles.In(styles.SelectorParam(`[data-wrap="true"]`), styles.WrapAnywhere()),
		),
		ui.PartStyle(partLineNumber, styles.InlineBlock(), styles.MinWBy(value.Literal("2ch")), styles.Me(4), styles.TextEnd(), styles.TextColor(ui.TokenInkFaint), styles.SelectNone()),

		ui.PartStyle(string(kindKeyword), styles.TextColor(ui.TokenInkError)),
		ui.PartStyle(string(kindType), styles.TextColor(ui.TokenInkWarning)),
		ui.PartStyle(string(kindFunction), styles.TextColor(ui.TokenInkInfo)),
		ui.PartStyle(string(kindBuiltin), styles.TextColor(ui.TokenInkInfo)),
		ui.PartStyle(string(kindConstant), styles.TextColor(ui.TokenInkInfo)),
		ui.PartStyle(string(kindString), styles.TextColor(ui.TokenInkSuccess)),
		ui.PartStyle(string(kindNumber), styles.TextColor(ui.TokenInkInfo)),
		ui.PartStyle(string(kindComment), styles.TextColor(ui.TokenInkFaint), styles.Italic()),
		ui.PartStyle(string(kindOperator), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(string(kindPunctuation), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(string(kindTag), styles.TextColor(ui.TokenInkError)),
		ui.PartStyle(string(kindAttribute), styles.TextColor(ui.TokenInkWarning)),
		ui.PartStyle(string(kindDeleted), styles.TextColor(ui.TokenInkError)),
		ui.PartStyle(string(kindInserted), styles.TextColor(ui.TokenInkSuccess)),
		ui.PartStyle(string(kindHeading), styles.FontBold()),
		ui.PartStyle(string(kindEmphasis), styles.Italic()),
		ui.PartStyle(string(kindStrong), styles.FontBold()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Subtle),
		ui.RootStyle(styles.BgColor(ui.TokenSurfaceSoft), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Outline),
		ui.RootStyle(styles.BgColor(ui.TokenSurface), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg()),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain)),

	ui.RecipeVariant(ui.KeySize, string(SizeSm),
		ui.PartStyle(partHeader, styles.TextXs()),
		ui.PartStyle(partContent, styles.TextXs(), styles.LeadingBy(value.Number(1.7))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeMd),
		ui.PartStyle(partHeader, styles.TextSm()),
		ui.PartStyle(partContent, styles.TextSm(), styles.LeadingBy(value.Number(1.7))),
	),
	ui.RecipeVariant(ui.KeySize, string(SizeLg),
		ui.PartStyle(partHeader, styles.TextSm()),
		ui.PartStyle(partContent, styles.TextBase(), styles.LeadingBy(value.Number(1.7))),
	),

	ui.RecipeVariant(keyWrap, "true",
		ui.PartStyle(partContent, styles.WhitespacePreWrap()),
		ui.PartStyle(partCode, styles.WBy(value.Percent(100))),
	),

	ui.RecipeDefault(ui.KeyVariant, string(Subtle)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
