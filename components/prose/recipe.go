package prose

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe styles the elements inside a prose. Lengths are in em, so they
// follow the prose's size and, for headings, the heading's own size.
var recipe = ui.NewRecipe("prose",
	ui.RecipeBase(
		ui.RootStyle(
			styles.TextColor(ui.TokenInk), styles.MaxWBy(value.Literal("65ch")), styles.WrapBreakWord(),
			styles.DirectChildren(styles.First(styles.Mt(0))), styles.DirectChildren(styles.Last(styles.Mb(0))),

			descendant("p, ul, ol, blockquote, pre, table, figure, dl", styles.MyBy(value.Em(1.25))),
			descendant("h1, h2, h3, h4, h5, h6", styles.TextColor(ui.TokenInk), styles.TextBalance()),
			descendant("h1", styles.TextSizeBy(value.Em(2.25)), styles.FontExtraBold(), styles.LeadingBy(value.Number(1.15)), styles.MtBy(value.Em(0)), styles.MbBy(value.Em(0.85))),
			descendant("h2", styles.TextSizeBy(value.Em(1.5)), styles.FontBold(), styles.LeadingBy(value.Number(1.35)), styles.MtBy(value.Em(2)), styles.MbBy(value.Em(0.9))),
			descendant("h3", styles.TextSizeBy(value.Em(1.25)), styles.FontSemibold(), styles.LeadingBy(value.Number(1.5)), styles.MtBy(value.Em(1.6)), styles.MbBy(value.Em(0.6))),
			descendant("h4, h5, h6", styles.TextSizeBy(value.Em(1)), styles.FontSemibold(), styles.MtBy(value.Em(1.5)), styles.MbBy(value.Em(0.5))),
			// The rule is more specific than the margins above, which it overrides.
			descendant(":is(h2, h3, h4) + :not(:first-child)", styles.Mt(0)),

			descendant("a", styles.TextColor(ui.TokenPaletteInk), styles.FontMedium(), styles.Underline(), styles.UnderlineOffset(3), styles.DecorColorBy(ui.TokenPaletteEdge)),
			descendant("a:hover", styles.DecorColorBy(value.Literal("currentColor"))),
			descendant("strong, b", styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
			descendant("mark", styles.BgColor(ui.TokenSurfaceWarning), styles.TextInherit(), styles.RoundedXs(), styles.PxBy(value.Em(0.125))),
			descendant("small", styles.TextSizeBy(value.Em(0.875))),

			descendant("ul", styles.ListDisc(), styles.PsBy(value.Em(1.625))),
			descendant("ol", styles.ListDecimal(), styles.PsBy(value.Em(1.625))),
			descendant("li", styles.MyBy(value.Em(0.5)), styles.PsBy(value.Em(0.375))),
			descendant("li", styles.Marker(styles.TextColor(ui.TokenInkFaint))),
			descendant("li > ul, li > ol", styles.MyBy(value.Em(0.75))),
			descendant("dt", styles.FontSemibold(), styles.MtBy(value.Em(1.25))),
			descendant("dd", styles.PsBy(value.Em(1.625)), styles.MtBy(value.Em(0.5))),

			descendant("blockquote", styles.PsBy(value.Em(1)), styles.BorderS(value.Literal("4px")), styles.BorderColor(ui.TokenEdgeStrong), styles.Italic(), styles.TextColor(ui.TokenInkSoft)),
			descendant("hr", styles.BorderT(), styles.BorderColor(ui.TokenEdge), styles.MyBy(value.Em(2.5))),

			descendant(":not(pre) > code", styles.FontMono(), styles.TextSizeBy(value.Em(0.875)), styles.BgColor(ui.TokenSurfaceTint), styles.PxBy(value.Em(0.35)), styles.PyBy(value.Em(0.15)), styles.RoundedSm()),
			descendant("pre", styles.FontMono(), styles.TextSizeBy(value.Em(0.875)), styles.LeadingBy(value.Number(1.7)), styles.BgColor(ui.TokenSurfaceSoft), styles.Border(), styles.BorderColor(ui.TokenEdge), styles.RoundedLg(), styles.PxBy(value.Em(1.15)), styles.PyBy(value.Em(0.85)), styles.OverflowXAuto()),
			descendant("pre code", styles.TextSizeBy(value.Literal("inherit")), styles.BgTransparent(), styles.P(0)),
			descendant("kbd", styles.FontMono(), styles.TextSizeBy(value.Em(0.85)), styles.BorderX(), styles.BorderT(), styles.BorderB(value.Literal("2px")), styles.BorderColor(ui.TokenEdge), styles.RoundedSm(), styles.PxBy(value.Em(0.35))),

			descendant("table", styles.WFull(), styles.TextSizeBy(value.Em(0.875)), styles.BorderCollapse(), styles.TextStart()),
			descendant("th", styles.FontSemibold(), styles.TextStart(), styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.PxBy(value.Em(0.6)), styles.PyBy(value.Em(0.5))),
			descendant("td", styles.BorderB(), styles.BorderColor(ui.TokenEdgeSoft), styles.PxBy(value.Em(0.6)), styles.PyBy(value.Em(0.5)), styles.AlignTop()),

			descendant("img, video, figure", styles.MaxWFull(), styles.RoundedLg()),
			descendant("figcaption", styles.TextSizeBy(value.Em(0.875)), styles.TextColor(ui.TokenInkSoft), styles.MtBy(value.Em(0.75))),
		),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextSm(), styles.LeadingBy(value.Number(1.7)))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextBase(), styles.LeadingBy(value.Number(1.75)))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextLg(), styles.LeadingBy(value.Number(1.8)))),
	ui.RecipeVariant(ui.KeySize, string(SizeXl), ui.RootStyle(styles.TextXl(), styles.LeadingBy(value.Number(1.8)))),

	ui.RecipeDefault(ui.KeySize, string(SizeMd)),
)
