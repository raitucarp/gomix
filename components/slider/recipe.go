package slider

// enhanced selects parts once the behaviour script runs.
var enhanced = SelectorParam("[data-enhanced]")

// inputFocused selects parts of a control whose native input has keyboard
// focus, so the drawn thumb of a single-value slider shows the ring.
var inputFocused = SelectorParam(":has(> .gomix-slider__input:focus-visible)")

// edgeStart and edgeEnd select the parts of a mark at the start or the end
// of the track.
var (
	edgeStart = SelectorParam(`[data-edge="start"]`)
	edgeEnd   = SelectorParam(`[data-edge="end"]`)
)

// writingVertical turns a native range input upright, lowest value at the
// bottom. The styles package has no writing-mode utility yet.
var writingVertical = []ApplyProp{CSSProperty("writing-mode", "vertical-lr"), CSSProperty("direction", "rtl")}

// sized gives a size its thumb side and track thickness, in pixels, and
// centres the thumb on its place along the track. The track stops half a
// thumb short of each end, so the thumb stays inside the slider at its
// lowest and highest values.
func sized(size Size, thumb float64, track float64) []RecipeOption {
	half := ValuePx(-thumb / 2)
	inset := ValuePx(thumb / 2)
	return []RecipeOption{
		RecipeVariant(KeySize, string(size), PartStyle(partThumb, WBy(ValuePx(thumb)), HValueBy(ValuePx(thumb)))),
		RecipeCompound(map[VariantKey]string{KeySize: string(size), KeyOrientation: string(OrientationHorizontal)},
			PartStyle(partThumb, MtBy(half), MsBy(half)),
			PartStyle(partTrack, HValueBy(ValuePx(track)), MxBy(inset)),
			PartStyle(partMarkerGroup, InsetXBy(inset)),
			PartStyle(partControl, MinHBy(ValuePx(thumb))),
		),
		RecipeCompound(map[VariantKey]string{KeySize: string(size), KeyOrientation: string(OrientationVertical)},
			PartStyle(partThumb, MbBy(half), MsBy(half)),
			PartStyle(partTrack, WBy(ValuePx(track)), MyBy(inset)),
			PartStyle(partMarkerGroup, InsetYBy(inset)),
			PartStyle(partControl, MinWBy(ValuePx(thumb))),
		),
	}
}

// recipe is the slider's default look.
var recipe = NewRecipe("slider", append([]RecipeOption{
	RecipeBase(
		RootStyle(Grid(), Gap(2), WFull(), CssData(SelectorParam("disabled"), Opacity(Number(0.6)))),
		PartStyle(partHeader, Flex(), ItemsCenter(), JustifyBetween(), Gap(2), TextSm()),
		PartStyle(partLabel, FontMedium(), TextColor(TokenInk)),
		PartStyle(partValueText, TextColor(TokenInkSoft), TabularNums()),
		PartStyle(partControl, Relative(), Flex(), Gap(2), Has(SelectorParam("> .gomix-slider__marker-group"), Mb(6))),
		PartStyle(partInput,
			M(0), Accent(TokenPaletteFill), CursorPointer(),
			Disabled(CursorNotAllowed()),
		),
		PartStyle(partTrack,
			Relative(), Grow(), roundedPill, BgColor(TokenSurfaceStrong),
			Is(SelectorParam("[hidden]"), Hidden()),
		),
		PartStyle(partRange, Absolute(), roundedPill, BgColor(TokenPaletteFill)),
		PartStyle(partThumb,
			Absolute(), circle, Border(ValuePx(2.0)), ShadowSm(),
			In(inputFocused, Shadow(focusRing)),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
		),
		PartStyle(partMarkerGroup, Absolute(), PointerEventsNone()),
		PartStyle(partMarker,
			Absolute(), Flex(), ItemsCenter(), Gap(1), TextXs(), TextColor(TokenInkSoft),
			Before(Content(Literal(`""`)), FlexNone(), W(1), H(1), circle, BgColor(TokenEdgeStrong)),
		),
		PartStyle(partMarkerLabel, WhitespaceNowrap(), TabularNums()),
	),

	RecipeVariant(keyMode, modeRange,
		PartStyle(partControl, FlexCol(), In(enhanced, FlexRow())),
		PartStyle(partInput, In(enhanced, SrOnly(), OverflowHidden())), // SrOnly alone emits overflow:overflow
		PartStyle(partThumb, CursorGrab(), CssData(SelectorParam("dragging"), CursorGrabbing())),
	),
	RecipeVariant(keyMode, modeSingle,
		PartStyle(partInput, In(enhanced, Absolute(), Inset(0), WFull(), HFull(), Opacity(Number(0)), Z(1))),
	),

	RecipeVariant(KeyOrientation, string(OrientationHorizontal),
		PartStyle(partControl, ItemsCenter()),
		PartStyle(partInput, WFull()),
		PartStyle(partRange, InsetY(0)),
		PartStyle(partThumb, TopBy(Percent(50))),
		PartStyle(partMarkerGroup, TopBy(Percent(100)), Mt(1)),
		PartStyle(partMarker, W(0), FlexCol()),
		PartStyle(partMarkerLabel, In(edgeStart, SelfStart()), In(edgeEnd, SelfEnd())),
	),
	RecipeVariant(KeyOrientation, string(OrientationVertical),
		RootStyle(InlineGrid(), WAuto(), JustifyItemsCenter()),
		PartStyle(partControl, H(48), JustifyCenter(), Has(SelectorParam("> .gomix-slider__marker-group"), Mb(0), Me(12))),
		PartStyle(partInput, append(writingVertical, HFull())...),
		PartStyle(partRange, InsetX(0)),
		PartStyle(partThumb, StartBy(Percent(50))),
		PartStyle(partMarkerGroup, StartBy(Percent(100)), Ms(2)),
		PartStyle(partMarker, H(0)),
	),

	RecipeVariant(KeyVariant, string(Outline),
		PartStyle(partThumb, BgColor(TokenSurface), BorderColor(TokenPaletteFill)),
	),
	RecipeVariant(KeyVariant, string(Solid),
		PartStyle(partThumb, BgColor(TokenPaletteFill), BorderColor(TokenSurface)),
	),

	RecipeDefault(KeyVariant, string(Outline)),
	RecipeDefault(KeySize, string(SizeMd)),
},
	append(append(sized(SizeSm, 16, 4), sized(SizeMd, 20, 6)...), sized(SizeLg, 24, 8)...)...)...,
)
