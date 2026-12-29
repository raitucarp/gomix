package prose

// recipe styles the elements inside a prose. Lengths are in em, so they
// follow the prose's size and, for headings, the heading's own size.
var recipe = NewRecipe("prose",
	RecipeBase(
		RootStyle(
			TextColor(TokenFg), MaxWBy(Literal("65ch")), WrapBreakWord(),
			DirectChildren(First(Mt(0))), DirectChildren(Last(Mb(0))),

			descendant("p, ul, ol, blockquote, pre, table, figure, dl", MyBy(ValueEm(1.25))),
			descendant("h1, h2, h3, h4, h5, h6", TextColor(TokenFg), TextBalance()),
			descendant("h1", TextSizeBy(ValueEm(2.25)), FontExtraBold(), LeadingBy(Number(1.15)), MtBy(ValueEm(0)), MbBy(ValueEm(0.85))),
			descendant("h2", TextSizeBy(ValueEm(1.5)), FontBold(), LeadingBy(Number(1.35)), MtBy(ValueEm(2)), MbBy(ValueEm(0.9))),
			descendant("h3", TextSizeBy(ValueEm(1.25)), FontSemibold(), LeadingBy(Number(1.5)), MtBy(ValueEm(1.6)), MbBy(ValueEm(0.6))),
			descendant("h4, h5, h6", TextSizeBy(ValueEm(1)), FontSemibold(), MtBy(ValueEm(1.5)), MbBy(ValueEm(0.5))),
			// The rule is more specific than the margins above, which it overrides.
			descendant(":is(h2, h3, h4) + :not(:first-child)", Mt(0)),

			descendant("a", TextColor(TokenPaletteFg), FontMedium(), Underline(), UnderlineOffset(3), DecorColorBy(TokenPaletteBorder)),
			descendant("a:hover", DecorColorBy(Literal("currentColor"))),
			descendant("strong, b", FontSemibold(), TextColor(TokenFg)),
			descendant("mark", BgColor(TokenBgWarning), TextInherit(), RoundedXs(), PxBy(ValueEm(0.125))),
			descendant("small", TextSizeBy(ValueEm(0.875))),

			descendant("ul", ListDisc(), PsBy(ValueEm(1.625))),
			descendant("ol", ListDecimal(), PsBy(ValueEm(1.625))),
			descendant("li", MyBy(ValueEm(0.5)), PsBy(ValueEm(0.375))),
			descendant("li", Marker(TextColor(TokenFgSubtle))),
			descendant("li > ul, li > ol", MyBy(ValueEm(0.75))),
			descendant("dt", FontSemibold(), MtBy(ValueEm(1.25))),
			descendant("dd", PsBy(ValueEm(1.625)), MtBy(ValueEm(0.5))),

			descendant("blockquote", PsBy(ValueEm(1)), BorderS(Literal("4px")), BorderColor(TokenBorderEmphasized), Italic(), TextColor(TokenFgMuted)),
			descendant("hr", BorderT(), BorderColor(TokenBorder), MyBy(ValueEm(2.5))),

			descendant(":not(pre) > code", FontMono(), TextSizeBy(ValueEm(0.875)), BgColor(TokenBgMuted), PxBy(ValueEm(0.35)), PyBy(ValueEm(0.15)), RoundedSm()),
			descendant("pre", FontMono(), TextSizeBy(ValueEm(0.875)), LeadingBy(Number(1.7)), BgColor(TokenBgSubtle), Border(), BorderColor(TokenBorder), RoundedLg(), PxBy(ValueEm(1.15)), PyBy(ValueEm(0.85)), OverflowXAuto()),
			descendant("pre code", TextSizeBy(Literal("inherit")), BgTransparent(), CssP(0)),
			descendant("kbd", FontMono(), TextSizeBy(ValueEm(0.85)), BorderX(), BorderT(), BorderB(Literal("2px")), BorderColor(TokenBorder), RoundedSm(), PxBy(ValueEm(0.35))),

			descendant("table", WFull(), TextSizeBy(ValueEm(0.875)), BorderCollapse(), TextStart()),
			descendant("th", FontSemibold(), TextStart(), BorderB(), BorderColor(TokenBorder), PxBy(ValueEm(0.6)), PyBy(ValueEm(0.5))),
			descendant("td", BorderB(), BorderColor(TokenBorderMuted), PxBy(ValueEm(0.6)), PyBy(ValueEm(0.5)), AlignTop()),

			descendant("img, video, figure", MaxWFull(), RoundedLg()),
			descendant("figcaption", TextSizeBy(ValueEm(0.875)), TextColor(TokenFgMuted), MtBy(ValueEm(0.75))),
		),
	),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextSm(), LeadingBy(Number(1.7)))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextBase(), LeadingBy(Number(1.75)))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextLg(), LeadingBy(Number(1.8)))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(TextXl(), LeadingBy(Number(1.8)))),

	RecipeDefault(KeySize, string(SizeMd)),
)
