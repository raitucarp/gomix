package utility

// utilityFamily is one CSS property and the utilities that write it.
type utilityFamily struct {
	Property string
	// Utilities are the family's names, as an app writes them.
	Utilities []string
	// OtherForms says which forms each name also comes in, if any.
	OtherForms string
}

// utilityCategory is a group of families, as Tailwind CSS groups them.
type utilityCategory struct {
	Group    *PageGroup
	Families []utilityFamily
}

// family is a family whose names have no other forms.
func family(property string, utilities ...string) utilityFamily {
	return utilityFamily{Property: property, Utilities: utilities}
}

// familyWithForms is a family whose names also come in other forms.
func familyWithForms(property string, otherForms string, utilities ...string) utilityFamily {
	return utilityFamily{Property: property, Utilities: utilities, OtherForms: otherForms}
}

// The colour forms of a family: one utility for each colour scale and the
// named colours, each of which Opacity fades.
const colourForms = "one per colour scale (Blue, BlueAlpha, BlueDark, BlueDarkAlpha, ..., and the Tailwind CSS palettes Emerald, Fuchsia, Rose, Zinc, Neutral, Stone, Mist and Taupe), each taking a step; and any colour utility fades with a chained Opacity, as BgBlue(500).Opacity(50)"

// utilityCategories is every utility of the styles package, by category.
// Its test checks that each name exists, so a renamed utility fails the
// build instead of misleading a reader.
var utilityCategories = []utilityCategory{
	{Group: LayoutGroup, Families: []utilityFamily{
		family("aspect-ratio", "Aspect", "AspectSquare", "AspectVideo", "AspectAuto"),
		family("columns", "Columns", "Columns3xs", "Columns2xs", "ColumnsXs", "ColumnsSm", "ColumnsMd", "ColumnsLg", "ColumnsXl", "Columns2xl", "Columns3xl", "Columns4xl", "Columns5xl", "Columns6xl", "Columns7xl", "ColumnsAuto"),
		family("break-after", "BreakAfterAuto", "BreakAfterAvoid", "BreakAfterAll", "BreakAfterAvoidPage", "BreakAfterPage", "BreakAfterLeft", "BreakAfterRight", "BreakAfterColumn"),
		family("break-before", "BreakBeforeAuto", "BreakBeforeAvoid", "BreakBeforeAll", "BreakBeforeAvoidPage", "BreakBeforePage", "BreakBeforeLeft", "BreakBeforeRight", "BreakBeforeColumn"),
		family("break-inside", "BreakInsideAuto", "BreakInsideAvoid", "BreakInsideAvoidPage", "BreakInsideAvoidColumn"),
		family("box-decoration-break", "BoxDecorationClone", "BoxDecorationSlice"),
		family("box-sizing", "BoxBorder", "BoxContent"),
		family("display", "Block", "Inline", "InlineBlock", "FlowRoot", "CssFlex", "InlineFlex", "CssGrid", "InlineGrid", "Contents", "CssTable", "InlineTable", "CssTableCaption", "CssTableCell", "TableColumn", "TableColumnGroup", "TableHeaderGroup", "TableRowGroup", "TableFooterGroup", "CssTableRow", "CssListItem", "Hidden"),
		family("visually hidden (position, size and clip)", "SrOnly", "NotSrOnly"),
		family("float", "FloatLeft", "FloatRight", "FloatStart", "FloatEnd", "FloatNone"),
		family("clear", "ClearLeft", "ClearRight", "ClearBoth", "ClearStart", "ClearEnd", "ClearNone"),
		family("isolation", "Isolate", "IsolationAuto"),
		family("object-fit", "ObjectContain", "ObjectCover", "ObjectFill", "ObjectNone", "ObjectScaleDown"),
		family("object-position", "ObjectTopLeft", "ObjectTop", "ObjectTopRight", "ObjectLeft", "ObjectCenter", "ObjectRight", "ObjectBottomLeft", "ObjectBottom", "ObjectBottomRight", "ObjectBy"),
		family("overflow", "OverflowAuto", "OverflowHidden", "OverflowClip", "OverflowVisible", "OverflowScroll", "OverflowXAuto", "OverflowXHidden", "OverflowXClip", "OverflowXVisible", "OverflowXScroll", "OverflowYAuto", "OverflowYHidden", "OverflowYClip", "OverflowYVisible", "OverflowYScroll"),
		family("overscroll-behavior", "OverscrollAuto", "OverscrollContain", "OverscrollNone", "OverscrollXAuto", "OverscrollXContain", "OverscrollXNone", "OverscrollYAuto", "OverscrollYContain", "OverscrollYNone"),
		family("position", "CssStatic", "Fixed", "Absolute", "Relative", "Sticky"),
		familyWithForms("inset, top, right, bottom, left", "Neg, Fraction, Px, Full, Auto and By, as NegTop, TopFraction, TopPx, TopFull, TopAuto, TopBy", "Inset", "InsetX", "InsetY", "Start", "End", "InsetBlockStart", "InsetBlockEnd", "Top", "Right", "Bottom", "Left"),
		family("visibility", "Visible", "Invisible", "Collapse"),
		family("z-index", "Z", "ZAuto", "ZBy"),
	}},
	{Group: FlexboxAndGridGroup, Families: []utilityFamily{
		family("flex-basis", "Basis", "BasisFraction", "BasisFull", "BasisAuto", "BasisPx", "Basis3xs", "Basis2xs", "BasisXs", "BasisSm", "BasisMd", "BasisLg", "BasisXl", "Basis2xl", "Basis3xl", "Basis4xl", "Basis5xl", "Basis6xl", "Basis7xl"),
		family("flex-direction", "FlexRow", "FlexRowReverse", "FlexCol", "FlexColReverse"),
		family("flex-wrap", "FlexWrap", "FlexWrapReverse", "FlexNoWrap"),
		family("flex", "FlexFraction", "FlexAuto", "FlexInitial", "FlexNone", "FlexBy"),
		family("flex-grow", "Grow", "GrowNumber", "GrowValue"),
		family("flex-shrink", "Shrink", "ShrinkBy"),
		family("order", "Order", "NegOrder", "OrderFirst", "OrderLast", "OrderBy"),
		family("grid-template-columns", "GridCols", "GridColsNone", "GridColsSubgrid", "GridColsAutoFit", "GridColumnTracks", "GridColsBy"),
		family("grid-column", "ColSpan", "ColSpanFull", "ColSpanBy", "ColStart", "NegColStart", "ColStartAuto", "ColStartBy", "ColEnd", "NegColEnd", "ColEndAuto", "ColEndBy", "CssCol", "NegCol", "ColAuto", "ColBy"),
		family("grid-template-rows", "GridRows", "GridRowsNone", "GridRowsSubgrid", "GridRowTracks", "GridRowsBy"),
		family("grid-row", "RowSpan", "RowSpanFull", "RowSpanBy", "RowStart", "NegRowStart", "RowStartAuto", "RowStartBy", "RowEnd", "NegRowEnd", "RowEndAuto", "RowEndBy", "Row", "NegRow", "RowAuto", "RowBy"),
		family("grid-auto-flow", "GridFlowRow", "GridFlowCol", "GridFlowDense", "GridFlowRowDense", "GridFlowColDense"),
		family("grid-auto-columns", "AutoCols", "AutoColsAuto", "AutoColsMin", "AutoColsMax", "AutoColsFr", "AutoColsBy"),
		family("grid-auto-rows", "AutoRows", "AutoRowsAuto", "AutoRowsMin", "AutoRowsMax", "AutoRowsFr", "AutoRowsBy"),
		family("gap", "Gap", "GapPx", "GapBy", "GapX", "GapXPx", "GapXBy", "GapY", "GapYPx", "GapYBy"),
		family("justify-content", "JustifyStart", "JustifyEnd", "JustifyEndSafe", "JustifyCenter", "JustifyCenterSafe", "JustifyBetween", "JustifyAround", "JustifyEvenly", "JustifyStretch", "JustifyBaseline", "JustifyNormal"),
		family("justify-items", "JustifyItemsStart", "JustifyItemsEnd", "JustifyItemsEndSafe", "JustifyItemsCenter", "JustifyItemsCenterSafe", "JustifyItemsStretch", "JustifyItemsNormal"),
		family("justify-self", "JustifySelfAuto", "JustifySelfStart", "JustifySelfCenter", "JustifySelfCenterSafe", "JustifySelfEnd", "JustifySelfEndSafe", "JustifySelfStretch"),
		family("align-content", "ContentNormal", "ContentCenter", "ContentStart", "ContentEnd", "ContentBetween", "ContentAround", "ContentEvenly", "ContentBaseline", "ContentStretch"),
		family("align-items", "ItemsStart", "ItemsEnd", "ItemsEndSafe", "ItemsCenter", "ItemsCenterSafe", "ItemsBaseline", "ItemsBaselineLast", "ItemsStretch"),
		family("align-self", "SelfAuto", "SelfStart", "SelfEnd", "SelfEndSafe", "SelfCenter", "SelfCenterSafe", "SelfStretch", "SelfBaseline", "SelfBaselineLast"),
		family("place-content", "PlaceContentCenter", "PlaceContentCenterSafe", "PlaceContentStart", "PlaceContentEnd", "PlaceContentEndSafe", "PlaceContentBetween", "PlaceContentAround", "PlaceContentEvenly", "PlaceContentBaseline", "PlaceContentStretch"),
		family("place-items", "PlaceItemsStart", "PlaceItemsEnd", "PlaceItemsEndSafe", "PlaceItemsCenter", "PlaceItemsCenterSafe", "PlaceItemsBaseline", "PlaceItemsStretch"),
		family("place-self", "PlaceSelfAuto", "PlaceSelfStart", "PlaceSelfEnd", "PlaceSelfEndSafe", "PlaceSelfCenter", "PlaceSelfCenterSafe", "PlaceSelfStretch"),
	}},
	{Group: SpacingGroup, Families: []utilityFamily{
		familyWithForms("padding", "Px and By, as PxPx and PxBy (and PPx, PBy for CssP)", "CssP", "Px", "Py", "Ps", "Pe", "PaddingBlockStart", "PaddingBlockEnd", "Pt", "Pr", "Pb", "Pl"),
		familyWithForms("margin", "Neg, Auto, Px and By, as NegMt, MtAuto, MtPx, MtBy", "M", "Mx", "My", "Ms", "Me", "MarginBlockStart", "MarginBlockEnd", "Mt", "Mr", "Mb", "Ml"),
		family("space between children", "SpaceX", "NegSpaceX", "SpaceXPx", "NegSpaceXPx", "SpaceXBy", "SpaceXReverse", "SpaceY", "NegSpaceY", "SpaceYPx", "NegSpaceYPx", "SpaceYBy", "SpaceYReverse"),
	}},
	{Group: SizingGroup, Families: []utilityFamily{
		family("width", "W", "WFraction", "W3xs", "W2xs", "WXs", "WSm", "WMd", "WLg", "WXl", "W2xl", "W3xl", "W4xl", "W5xl", "W6xl", "W7xl", "WAuto", "WPx", "WFull", "WScreen", "WDvw", "WDvh", "WLvw", "WLvh", "WSvw", "WSvh", "WMin", "WMax", "WFit", "WBy"),
		family("min-width", "MinW", "MinWFraction", "MinW3xs", "MinW2xs", "MinWXs", "MinWSm", "MinWMd", "MinWLg", "MinWXl", "MinW2xl", "MinW3xl", "MinW4xl", "MinW5xl", "MinW6xl", "MinW7xl", "MinWAuto", "MinWPx", "MinWFull", "MinWScreen", "MinWDvw", "MinWDvh", "MinWLvw", "MinWLvh", "MinWSvw", "MinWSvh", "MinWMin", "MinWMax", "MinWFit", "MinWBy"),
		family("max-width", "MaxW", "MaxWFraction", "MaxW3xs", "MaxW2xs", "MaxWXs", "MaxWSm", "MaxWMd", "MaxWLg", "MaxWXl", "MaxW2xl", "MaxW3xl", "MaxW4xl", "MaxW5xl", "MaxW6xl", "MaxW7xl", "MaxWNone", "MaxWPx", "MaxWFull", "MaxWScreen", "MaxWDvw", "MaxWDvh", "MaxWLvw", "MaxWLvh", "MaxWSvw", "MaxWSvh", "MaxWMin", "MaxWMax", "MaxWFit", "CssContainer", "MaxWBy"),
		family("height", "H", "HFraction", "HAuto", "HPx", "HFull", "HScreen", "HDvw", "HDvh", "HLvw", "HLvh", "HSvw", "HSvh", "HMin", "HMax", "HFit", "HLh", "HValueBy"),
		family("min-height", "MinH", "MinHFraction", "MinHAuto", "MinHPx", "MinHFull", "MinHScreen", "MinHDvw", "MinHDvh", "MinHLvw", "MinHLvh", "MinHSvw", "MinHSvh", "MinHMin", "MinHMax", "MinHFit", "MinHLh", "MinHBy"),
		family("max-height", "MaxH", "MaxHFraction", "MaxHNone", "MaxHPx", "MaxHFull", "MaxHScreen", "MaxHDvw", "MaxHDvh", "MaxHLvw", "MaxHLvh", "MaxHSvw", "MaxHSvh", "MaxHMin", "MaxHMax", "MaxHFit", "MaxHLh", "MaxHBy"),
		family("width and height", "Size", "SizeFraction", "SizeAuto", "SizePx", "SizeDvw", "SizeDvh", "SizeLvw", "SizeLvh", "SizeSvw", "SizeSvh", "SizeMin", "SizeMax", "SizeFit", "SizeFull", "SizeBy"),
		family("inline-size", "InlineSize", "InlineSizeFraction", "InlineSize3xs", "InlineSize2xs", "InlineSizeXs", "InlineSizeSm", "InlineSizeMd", "InlineSizeLg", "InlineSizeXl", "InlineSize2xl", "InlineSize3xl", "InlineSize4xl", "InlineSize5xl", "InlineSize6xl", "InlineSize7xl", "InlineSizeAuto", "InlineSizePx", "InlineSizeFull", "InlineSizeScreen", "InlineSizeDvw", "InlineSizeDvh", "InlineSizeLvw", "InlineSizeLvh", "InlineSizeSvw", "InlineSizeSvh", "InlineSizeMin", "InlineSizeMax", "InlineSizeFit", "InlineSizeBy"),
		family("min-inline-size", "MinInlineSize", "MinInlineSizeFraction", "MinInlineSize3xs", "MinInlineSize2xs", "MinInlineSizeXs", "MinInlineSizeSm", "MinInlineSizeMd", "MinInlineSizeLg", "MinInlineSizeXl", "MinInlineSize2xl", "MinInlineSize3xl", "MinInlineSize4xl", "MinInlineSize5xl", "MinInlineSize6xl", "MinInlineSize7xl", "MinInlineSizeAuto", "MinInlineSizePx", "MinInlineSizeFull", "MinInlineSizeScreen", "MinInlineSizeDvw", "MinInlineSizeDvh", "MinInlineSizeLvw", "MinInlineSizeLvh", "MinInlineSizeSvw", "MinInlineSizeSvh", "MinInlineSizeMin", "MinInlineSizeMax", "MinInlineSizeFit", "MinInlineSizeBy"),
		family("max-inline-size", "MaxInlineSize", "MaxInlineSizeFraction", "MaxInlineSize3xs", "MaxInlineSize2xs", "MaxInlineSizeXs", "MaxInlineSizeSm", "MaxInlineSizeMd", "MaxInlineSizeLg", "MaxInlineSizeXl", "MaxInlineSize2xl", "MaxInlineSize3xl", "MaxInlineSize4xl", "MaxInlineSize5xl", "MaxInlineSize6xl", "MaxInlineSize7xl", "MaxInlineSizeNone", "MaxInlineSizePx", "MaxInlineSizeFull", "MaxInlineSizeScreen", "MaxInlineSizeDvw", "MaxInlineSizeDvh", "MaxInlineSizeLvw", "MaxInlineSizeLvh", "MaxInlineSizeSvw", "MaxInlineSizeSvh", "MaxInlineSizeMin", "MaxInlineSizeMax", "MaxInlineSizeFit", "MaxInlineSizeBy"),
		family("block-size", "BlockSize", "BlockSizeFraction", "BlockSizeAuto", "BlockSizePx", "BlockSizeFull", "BlockSizeScreen", "BlockSizeDvw", "BlockSizeDvh", "BlockSizeLvw", "BlockSizeLvh", "BlockSizeSvw", "BlockSizeSvh", "BlockSizeMin", "BlockSizeMax", "BlockSizeFit", "BlockSizeLh", "BlockSizeBy"),
		family("min-block-size", "MinBlockSize", "MinBlockSizeFraction", "MinBlockSizeAuto", "MinBlockSizePx", "MinBlockSizeFull", "MinBlockSizeScreen", "MinBlockSizeDvw", "MinBlockSizeDvh", "MinBlockSizeLvw", "MinBlockSizeLvh", "MinBlockSizeSvw", "MinBlockSizeSvh", "MinBlockSizeMin", "MinBlockSizeMax", "MinBlockSizeFit", "MinBlockSizeLh", "MinBlockSizeBy"),
		family("max-block-size", "MaxBlockSize", "MaxBlockSizeFraction", "MaxBlockSizeNone", "MaxBlockSizePx", "MaxBlockSizeFull", "MaxBlockSizeScreen", "MaxBlockSizeDvw", "MaxBlockSizeDvh", "MaxBlockSizeLvw", "MaxBlockSizeLvh", "MaxBlockSizeSvw", "MaxBlockSizeSvh", "MaxBlockSizeMin", "MaxBlockSizeMax", "MaxBlockSizeFit", "MaxBlockSizeLh", "MaxBlockSizeBy"),
	}},
	{Group: TypographyGroup, Families: []utilityFamily{
		family("font-family", "FontSans", "FontSerif", "FontMono", "FontFamilyBy"),
		family("font-size", "TextXs", "TextSm", "TextBase", "TextLg", "TextXl", "Text2xl", "Text3xl", "Text4xl", "Text5xl", "Text6xl", "Text7xl", "Text8xl", "Text9xl", "TextSizeBy"),
		family("font-smoothing", "Antialiazed", "SubPixelAntialiazed"),
		family("font-style", "Italic", "NotItalic"),
		family("font-weight", "FontThin", "FontExtraLight", "FontLight", "FontNormal", "FontMedium", "FontSemibold", "FontBold", "FontExtraBold", "FontBlack", "FontWeightBy"),
		family("font-stretch", "FontStretchUltraCondensed", "FontStretchExtraCondensed", "FontStretchCondensed", "FontStretchSemiCondensed", "FontStretchNormal", "FontStretchSemiExpanded", "FontStretchExpanded", "FontStretchExtraExpanded", "FontStretchUltraExpanded", "FontStretchPercentage", "FontStretchBy"),
		family("font-feature-settings", "FontFeatureSettingsBy"),
		family("font-variant-numeric", "NormalNums", "Ordinal", "SlashedZero", "LiningNums", "OldStyleNums", "ProportionalNums", "TabularNums", "DiagonalFractions", "StackedFractions"),
		family("letter-spacing", "TrackingTighter", "TrackingTight", "TrackingNormal", "TrackingWide", "TrackingWider", "TrackingWidest", "TrackingBy"),
		family("line-clamp", "LineClamp", "LineClampNone", "LineClampBy"),
		family("line-height", "Leading", "LeadingNone", "LeadingBy"),
		family("list-style-image", "ListImage", "ListImageNone"),
		family("list-style-position", "ListInside", "ListOutside"),
		family("list-style-type", "ListDisc", "ListDecimal", "ListNone", "CssList"),
		family("text-align", "TextLeft", "TextCenter", "TextRight", "TextJustify", "TextStart", "TextEnd"),
		familyWithForms("color", colourForms, "TextColor", "TextInherit", "TextCurrent", "TextTransparent", "TextBlack", "TextWhite", "TextBlackAlpha", "TextWhiteAlpha"),
		family("text-decoration-line", "Underline", "Overline", "LineThrough", "NoUnderline"),
		familyWithForms("text-decoration-color", colourForms, "DecorColorBy", "DecorInherit", "DecorCurrent", "DecorTransparent", "DecorBlack", "DecorWhite", "DecorBlackAlpha", "DecorWhiteAlpha"),
		family("text-decoration-style", "DecorationSolid", "DecorationDouble", "DecorationDotted", "DecorationDashed", "DecorationWavy"),
		family("text-decoration-thickness", "Decoration", "DecorationFromFont", "DecorationAuto", "DecorationBy"),
		family("text-underline-offset", "UnderlineOffset", "NegUnderlineOffset", "UnderlineOffsetAuto", "UnderlineOffsetBy"),
		family("text-transform", "Uppercase", "Lowercase", "Capitalize", "NormalCase"),
		family("text-overflow", "Truncate", "TextEllipsis", "TextClip"),
		family("text-wrap", "TextWrap", "TextNoWrap", "TextBalance", "TextPretty"),
		family("text-indent", "Indent", "NegIndent", "IndentPx", "NegIndentPx", "IndentBy"),
		familyWithForms("text-shadow", colourForms, "TextShadow2xs", "TextShadowXs", "TextShadowSm", "TextShadowMd", "TextShadowLg", "TextShadowXl", "TextShadow2xl", "TextShadowNone", "TextShadow", "TextShadowColor"),
		family("tab-size", "TabSize", "TabSizeBy"),
		family("vertical-align", "AlignBaseline", "AlignTop", "AlignMiddle", "AlignBottom", "AlignTextTop", "AlignTextBottom", "AlignSub", "AlignSuper", "AlignBy"),
		family("white-space", "WhitespaceNormal", "WhitespaceNowrap", "WhitespacePre", "WhitespacePreLine", "WhitespacePreWrap", "WhitespaceBreakSpaces"),
		family("word-break", "BreakNormal", "BreakAll", "BreakKeep"),
		family("overflow-wrap", "WrapBreakWord", "WrapAnywhere", "WrapNormal"),
		family("hyphens", "HyphensNone", "HyphensManual", "HyphensAuto"),
		family("content", "CssContent", "ContentNone"),
	}},
	{Group: BackgroundsGroup, Families: []utilityFamily{
		family("background-attachment", "BgFixed", "BgLocal", "BgScroll"),
		family("background-clip", "BgClipBorder", "BgClipPadding", "BgClipContent", "BgClipText"),
		familyWithForms("background-color", colourForms, "BgColor", "BgInherit", "BgCurrent", "BgTransparent", "BgBlack", "BgWhite", "BgBlackAlpha", "BgWhiteAlpha"),
		family("background-image", "Bg", "BgNone", "BgLinear", "BgLinearToT", "BgLinearToTr", "BgLinearToR", "BgLinearToBr", "BgLinearToB", "BgLinearToBl", "BgLinearToL", "BgLinearToTl", "BgRadial", "BgConic"),
		family("gradient colour stops", "From", "Via", "To"),
		family("background-origin", "BgOriginBorder", "BgOriginPadding", "BgOriginContent"),
		family("background-position", "BgTopLeft", "BgTop", "BgTopRight", "BgLeft", "BgCenter", "BgRight", "BgBottomLeft", "BgBottom", "BgBottomRight", "BgPosition"),
		family("background-repeat", "BgRepeat", "BgRepeatX", "BgRepeatY", "BgRepeatSpace", "BgRepeatRound", "BgNoRepeat"),
		family("background-size", "BgAuto", "BgCover", "BgContain", "BgSize"),
	}},
	{Group: BordersGroup, Families: []utilityFamily{
		familyWithForms("border-radius", "one per side and corner, with the same steps: RoundedT, RoundedR, RoundedB, RoundedL, RoundedS, RoundedE, RoundedTl, RoundedTr, RoundedBr, RoundedBl, RoundedSs, RoundedSe, RoundedEe, RoundedEs (as RoundedTLg)", "RoundedXs", "RoundedSm", "RoundedMd", "RoundedLg", "RoundedXl", "Rounded2xl", "Rounded3xl", "Rounded4Xl", "RoundedNone", "RoundedFull", "Rounded"),
		family("border-width", "Border", "BorderX", "BorderY", "BorderS", "BorderE", "BorderBlockStart", "BorderBlockEnd", "BorderT", "BorderR", "BorderB", "BorderL"),
		familyWithForms("border-color", colourForms+"; and one per side: BorderXColor, BorderYColor, BorderStartColor, BorderEndColor, BorderBlockStartColor, BorderBlockEndColor, BorderTopColor, BorderRightColor, BorderBottomColor, BorderLeftColor", "BorderColor", "BorderInherit", "BorderCurrent", "BorderTransparent", "BorderBlack", "BorderWhite", "BorderBlackAlpha", "BorderWhiteAlpha"),
		family("border-style", "BorderSolid", "BorderDashed", "BorderDotted", "BorderDouble", "BorderHidden", "BorderNone"),
		family("divide width (borders between children)", "DivideX", "DivideY", "DivideXReverse", "DivideYReverse"),
		familyWithForms("divide colour", colourForms, "DivideColor", "DivideInherit", "DivideCurrent", "DivideTransparent", "DivideBlack", "DivideWhite", "DivideBlackAlpha", "DivideWhiteAlpha"),
		family("divide style", "DivideSolid", "DivideDashed", "DivideDotted", "DivideDouble", "DivideHidden", "DivideNone"),
		family("outline-width", "Outline"),
		familyWithForms("outline-color", colourForms, "OutlineColor", "OutlineInherit", "OutlineCurrent", "OutlineTransparent", "OutlineBlack", "OutlineWhite", "OutlineBlackAlpha", "OutlineWhiteAlpha"),
		family("outline-style", "OutlineSolid", "OutlineDashed", "OutlineDotted", "OutlineDouble", "OutlineHidden", "OutlineNone"),
		family("outline-offset", "OutlineOffset"),
	}},
	{Group: EffectsGroup, Families: []utilityFamily{
		familyWithForms("box-shadow", colourForms, "Shadow2xs", "ShadowXs", "ShadowSm", "ShadowMd", "ShadowLg", "ShadowXl", "Shadow2xl", "ShadowNone", "Shadow", "ShadowColor"),
		familyWithForms("inset box-shadow", colourForms, "InsetShadow2xs", "InsetShadowXs", "InsetShadowSm", "InsetShadowMd", "InsetShadowLg", "InsetShadowXl", "InsetShadow2xl", "InsetShadowNone", "InsetShadow", "InsetShadowColor"),
		familyWithForms("ring (a box-shadow outline)", colourForms, "Ring", "RingColor", "InsetRing", "InsetRingColor"),
		family("opacity", "Opacity"),
		family("mix-blend-mode", "MixBlendNormal", "MixBlendMultiply", "MixBlendScreen", "MixBlendOverlay", "MixBlendDarken", "MixBlendLighten", "MixBlendColorDodge", "MixBlendColorBurn", "MixBlendHardLight", "MixBlendSoftLight", "MixBlendDifference", "MixBlendExclusion", "MixBlendHue", "MixBlendSaturation", "MixBlendColor", "MixBlendLuminosity", "MixBlendPlusDarker", "MixBlendPlusLighter"),
		family("background-blend-mode", "BgBlendNormal", "BgBlendMultiply", "BgBlendScreen", "BgBlendOverlay", "BgBlendDarken", "BgBlendLighten", "BgBlendColorDodge", "BgBlendColorBurn", "BgBlendHardLight", "BgBlendSoftLight", "BgBlendDifference", "BgBlendExclusion", "BgBlendHue", "BgBlendSaturation", "BgBlendColor", "BgBlendLuminosity"),
		familyWithForms("mask-image", "the From and To utilities also come one per colour scale, as the colour stop (MaskLinearFromBlue, MaskLinearFromBlueAlpha, MaskLinearToEmerald, ...), each taking a step", "Mask", "MaskNone", "MaskLinear", "MaskLinearFrom", "MaskLinearTo", "MaskTopFrom", "MaskTopTo", "MaskRightFrom", "MaskRightTo", "MaskBottomFrom", "MaskBottomTo", "MaskLeftFrom", "MaskLeftTo", "MaskXFrom", "MaskXTo", "MaskYFrom", "MaskYTo", "MaskRadial", "MaskRadialFrom", "MaskRadialTo", "MaskCircle", "MaskEllipse", "MaskRadialClosestCorner", "MaskRadialClosestSide", "MaskRadialFarthestCorner", "MaskRadialFarthestSide", "MaskRadialAtTopLeft", "MaskRadialAtTop", "MaskRadialAtTopRight", "MaskRadialAtLeft", "MaskRadialAtCenter", "MaskRadialAtRight", "MaskRadialAtBottomLeft", "MaskRadialAtBottom", "MaskRadialAtBottomRight", "MaskConic", "MaskConicFrom", "MaskConicTo"),
		family("mask-clip", "MaskClipBorder", "MaskClipPadding", "MaskClipContent", "MaskClipFill", "MaskClipStroke", "MaskClipView", "MaskNoClip"),
		family("mask-composite", "MaskAdd", "MaskSubtract", "MaskIntersect", "MaskExclude"),
		family("mask-mode", "MaskAlpha", "MaskLuminance", "MaskMatch"),
		family("mask-origin", "MaskOriginBorder", "MaskOriginPadding", "MaskOriginContent", "MaskOriginFill", "MaskOriginStroke", "MaskOriginView"),
		family("mask-position", "MaskTopLeft", "MaskTop", "MaskTopRight", "MaskLeft", "MaskCenter", "MaskRight", "MaskBottomLeft", "MaskBottom", "MaskBottomRight", "MaskPosition"),
		family("mask-repeat", "MaskRepeat", "MaskRepeatX", "MaskRepeatY", "MaskRepeatSpace", "MaskRepeatRound", "MaskNoRepeat"),
		family("mask-size", "MaskAuto", "MaskCover", "MaskContain", "MaskSize"),
		family("mask-type", "MaskTypeAlpha", "MaskTypeLuminance"),
	}},
	{Group: FiltersGroup, Families: []utilityFamily{
		family("filter", "Filter", "FilterNone", "Blur", "BlurXs", "BlurSm", "BlurMd", "BlurLg", "BlurXl", "Blur2xl", "Blur3xl", "BlurNone", "Brightness", "Contrast", "HueRotate", "Invert", "Saturate", "Sepia"),
		familyWithForms("filter: drop-shadow", colourForms, "DropShadow2xs", "DropShadowXs", "DropShadowSm", "DropShadowMd", "DropShadowLg", "DropShadowXl", "DropShadow2xl", "DropShadowNone", "DropShadow", "DropShadowColor"),
		family("backdrop-filter", "BackdropFilter", "BackdropFilterNone", "BackdropBlur", "BackdropBlurXs", "BackdropBlurSm", "BackdropBlurMd", "BackdropBlurLg", "BackdropBlurXl", "BackdropBlur2xl", "BackdropBlur3xl", "BackdropBlurNone", "BackdropBrightness", "BackdropOpacity", "BackdropOpacityBy", "BackdropContrast", "BackdropHueRotate", "BackdropInvert", "BackdropSaturate", "BackdropSepia"),
	}},
	{Group: TablesGroup, Families: []utilityFamily{
		family("border-collapse", "BorderCollapse", "BorderSeparate"),
		family("border-spacing", "BorderSpacing", "BorderSpacingPx", "BorderSpacingX", "BorderSpacingXPx", "BorderSpacingY", "BorderSpacingYPx"),
		family("table-layout", "TableAuto", "TableFixed"),
		family("caption-side", "CaptionTop", "CaptionBottom"),
	}},
	{Group: TransitionsAndAnimationGroup, Families: []utilityFamily{
		family("transition-property", "Transition", "TransitionAll", "TransitionColors", "TransitionOpacity", "TransitionShadow", "TransitionTransform", "TransitionNone"),
		family("transition-behavior", "TransitionNormal", "TransitionDiscrete"),
		family("transition-duration", "Duration", "DurationInitial"),
		family("transition-timing-function", "EaseLinear", "EaseIn", "EaseOut", "EaseInOut", "EaseInitial", "Ease"),
		family("transition-delay", "Delay"),
		family("animation", "AnimateSpin", "AnimatePing", "AnimatePulse", "AnimateBounce", "AnimateNone", "Animate"),
	}},
	{Group: TransformsGroup, Families: []utilityFamily{
		family("backface-visibility", "BackfaceHidden", "BackfaceVisible"),
		family("perspective", "PerspectiveDramatic", "PerspectiveNear", "PerspectiveNormal", "PerspectiveMidrange", "PerspectiveDistant", "PerspectiveNone", "Perspective"),
		family("perspective-origin", "PerspectiveOriginCenter", "PerspectiveOriginTop", "PerspectiveOriginTopRight", "PerspectiveOriginRight", "PerspectiveOriginBottomRight", "PerspectiveOriginBottom", "PerspectiveOriginBottomLeft", "PerspectiveOriginLeft", "PerspectiveOriginTopLeft", "PerspectiveOrigin"),
		family("rotate", "Rotate", "RotateX", "RotateY", "RotateZ", "RotateNone"),
		family("scale", "Scale", "ScaleX", "ScaleY", "ScaleZ", "Scale3d", "ScaleNone"),
		family("transform: skew", "Skew", "SkewX", "SkewY"),
		family("transform", "Transform", "TransformNone", "TransformGpu", "TransformCpu"),
		family("transform-origin", "OriginCenter", "OriginTop", "OriginTopRight", "OriginRight", "OriginBottomRight", "OriginBottom", "OriginBottomLeft", "OriginLeft", "OriginTopLeft", "Origin"),
		family("transform-style", "Transform3d", "TransformFlat"),
		familyWithForms("translate", "Neg, Full and Px, as NegTranslateX, TranslateXFull, TranslateXPx", "Translate", "TranslateX", "TranslateY", "TranslateZ", "TranslateXY", "TranslateNone"),
		family("zoom", "Zoom", "ZoomBy"),
	}},
	{Group: InteractivityGroup, Families: []utilityFamily{
		familyWithForms("accent-color", colourForms, "Accent", "AccentInherit", "AccentCurrent", "AccentTransparent", "AccentBlack", "AccentWhite", "AccentBlackAlpha", "AccentWhiteAlpha"),
		family("appearance", "AppearanceNone", "AppearanceAuto"),
		family("customizable select", "AppearanceBaseSelect", "SelectPicker", "SelectPickerIcon", "OptionCheckmark"),
		familyWithForms("caret-color", colourForms, "Caret", "CaretInherit", "CaretCurrent", "CaretTransparent", "CaretBlack", "CaretWhite", "CaretBlackAlpha", "CaretWhiteAlpha"),
		family("color-scheme", "SchemeNormal", "SchemeDark", "SchemeLight", "SchemeLightDark", "SchemeOnlyDark", "SchemeOnlyLight"),
		family("cursor", "CursorAuto", "CursorDefault", "CursorPointer", "CursorWait", "CursorText", "CursorMove", "CursorHelp", "CursorNotAllowed", "CursorNone", "CursorContextMenu", "CursorProgress", "CursorCell", "CursorCrosshair", "CursorVerticalText", "CursorAlias", "CursorCopy", "CursorNoDrop", "CursorGrab", "CursorGrabbing", "CursorAllScroll", "CursorColResize", "CursorRowResize", "CursorNResize", "CursorEResize", "CursorSResize", "CursorWResize", "CursorNeResize", "CursorNwResize", "CursorSeResize", "CursorSwResize", "CursorEwResize", "CursorNsResize", "CursorNeswResize", "CursorNwseResize", "CursorZoomIn", "CursorZoomOut", "Cursor"),
		family("field-sizing", "FieldSizingFixed", "FieldSizingContent"),
		family("forced-color-adjust", "ForcedColorAdjustAuto", "ForcedColorAdjustNone"),
		family("pointer-events", "PointerEventsAuto", "PointerEventsNone"),
		family("resize", "Resize", "ResizeX", "ResizeY", "ResizeNone"),
		family("scroll-behavior", "ScrollAuto", "ScrollSmooth"),
		familyWithForms("scroll-margin", "Px and NegPx, as ScrollMtPx and NegScrollMtPx; and for the block sides Neg, Px, NegPx and By, as NegScrollMarginBlockStart, ScrollMarginBlockStartPx, ScrollMarginBlockStartBy", "ScrollM", "ScrollMx", "ScrollMy", "ScrollMs", "ScrollMe", "ScrollMarginBlockStart", "ScrollMarginBlockEnd", "ScrollMt", "ScrollMr", "ScrollMb", "ScrollMl"),
		familyWithForms("scroll-padding", "Px, as ScrollPtPx; and for the block sides Px and By, as ScrollPaddingBlockStartPx, ScrollPaddingBlockStartBy", "ScrollP", "ScrollPx", "ScrollPy", "ScrollPs", "ScrollPe", "ScrollPaddingBlockStart", "ScrollPaddingBlockEnd", "ScrollPt", "ScrollPr", "ScrollPb", "ScrollPl"),
		family("scroll-snap-align", "SnapStart", "SnapEnd", "SnapCenter", "SnapAlignNone"),
		family("scroll-snap-stop", "SnapNormal", "SnapAlways"),
		family("scroll-snap-type", "SnapNone", "SnapX", "SnapY", "SnapBoth", "SnapMandatory", "SnapProximity"),
		familyWithForms("scrollbar", "ScrollbarThumb and ScrollbarTrack also come "+colourForms, "ScrollbarAuto", "ScrollbarThin", "ScrollbarNone", "ScrollbarGutterAuto", "ScrollbarGutterStable", "ScrollbarGutterStableBothEdges", "ScrollbarColor", "ScrollbarThumbColor", "ScrollbarTrackColor", "ScrollbarThumbInherit", "ScrollbarThumbCurrent", "ScrollbarThumbTransparent", "ScrollbarThumbBlack", "ScrollbarThumbWhite", "ScrollbarTrackInherit", "ScrollbarTrackCurrent", "ScrollbarTrackTransparent", "ScrollbarTrackBlack", "ScrollbarTrackWhite", "ScrollbarColorTransparent"),
		family("touch-action", "TouchAuto", "TouchNone", "TouchPanX", "TouchPanLeft", "TouchPanRight", "TouchPanY", "TouchPanUp", "TouchPanDown", "TouchPinchZoom", "TouchManipulation"),
		family("user-select", "SelectNone", "SelectText", "SelectAll", "SelectAuto"),
		family("will-change", "WillChangeAuto", "WillChangeScroll", "WillChangeContents", "WillChangeTransform", "WillChange"),
		family("anchor positioning", "AnchorName", "PositionAnchor", "PositionArea", "PositionTryFallbacks"),
	}},
	{Group: VectorGraphicsGroup, Families: []utilityFamily{
		familyWithForms("fill", colourForms, "Fill", "FillNone", "FillInherit", "FillCurrent", "FillTransparent", "FillBlack", "FillWhite", "FillBlackAlpha", "FillWhiteAlpha"),
		familyWithForms("stroke", colourForms, "StrokeColor", "StrokeNone", "StrokeInherit", "StrokeCurrent", "StrokeTransparent", "StrokeBlack", "StrokeWhite", "StrokeBlackAlpha", "StrokeWhiteAlpha"),
		family("stroke-width", "Stroke"),
	}},
	{Group: AnyPropertyGroup, Families: []utilityFamily{
		family("any declaration, written as it is", "CSSProperty"),
	}},
}
