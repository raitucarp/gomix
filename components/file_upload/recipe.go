package file_upload

// hiddenWhileHidden keeps a part with the hidden attribute out of view,
// though the recipe gives it a display.
var hiddenWhileHidden = Is(SelectorParam("[hidden]"), Hidden())

// The states of the root the parts follow: enhanced by the script (the
// native input hides behind the drop area), its input focused (the parts
// that open the picker light up), disabled and invalid. The last two are
// spelled out so they outrank the hover and focus looks.
var (
	enhanced     = SelectorParam("[data-enhanced]")
	inputFocused = SelectorParam(":has(> .gomix-file-upload__input:focus-visible)")
	disabled     = SelectorParam(".gomix-file-upload[data-disabled] > *")
	invalid      = SelectorParam(".gomix-file-upload[data-invalid] > *")
)

// recipe is the file upload's default look.
var recipe = NewRecipe("file-upload",
	RecipeBase(
		RootStyle(Relative(), Grid(), Gap(3), WFull(), TextSm()),
		PartStyle(partInput,
			MaxWFull(), TextColor(TokenInkSoft),
			In(enhanced, SrOnly(), OverflowHidden()), // SrOnly alone emits overflow:overflow
		),
		PartStyle(partLabel, FontMedium(), TextColor(TokenInk)),
		PartStyle(partDropzone,
			Flex(), FlexCol(), ItemsCenter(), JustifyCenter(), Gap(2), MinH(40), Px(6), Py(8),
			Border(ValuePx(2.0)), BorderDashed(), BorderColor(TokenEdge), RoundedLg(),
			BgColor(TokenSurface), TextCenter(), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenSurfaceSoft)),
			In(inputFocused, BorderColor(TokenPaletteHalo), Shadow(focusRing)),
			CssData(SelectorParam("dragging"), BorderColor(TokenPaletteFill), BgColor(TokenPaletteSurfaceSoft)),
			Is(invalid, BorderColor(TokenEdgeError)),
			Is(disabled, Opacity(Number(0.5)), CursorNotAllowed(), Hover(BgColor(TokenSurface))),
		),
		PartStyle(partDropzoneIcon, Flex(), TextColor(TokenInkSoft), Text2xl()),
		PartStyle(partDropzoneText, FontMedium(), TextColor(TokenInk)),
		PartStyle(partDropzoneHint, TextXs(), TextColor(TokenInkSoft)),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(9), Px(3), JustifySelfStart(),
			Border(), BorderColor(TokenEdge), RoundedMd(), BgColor(TokenSurface),
			FontMedium(), TextColor(TokenInk), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenSurfaceTint)),
			In(inputFocused, Shadow(focusRing)),
			Is(disabled, Opacity(Number(0.5)), CursorNotAllowed()),
		),
		PartStyle(partItemGroup, Grid(), Gap(2), ListNone(), M(0), CssP(0), hiddenWhileHidden),
		PartStyle(partItem,
			Flex(), ItemsCenter(), Gap(3), CssP(3), MinW(0),
			Border(), BorderColor(TokenEdgeFaint), RoundedMd(), BgColor(TokenSurface),
		),
		PartStyle(partItemPreview,
			Flex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(10), H(10),
			RoundedSm(), BgColor(TokenSurfaceTint), TextColor(TokenInkSoft), TextLg(), OverflowHidden(),
		),
		PartStyle(partItemPreviewIcon, Flex(), In(SelectorParam("[data-image]"), Hidden())),
		PartStyle(partItemPreviewImage, WFull(), HFull(), ObjectCover(), hiddenWhileHidden),
		PartStyle(partItemText, Grid(), MinW(0), Grow()),
		PartStyle(partItemName, Truncate(), FontMedium(), TextColor(TokenInk)),
		PartStyle(partItemSizeText, TextXs(), TextColor(TokenInkSoft)),
		PartStyle(partItemDeleteTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(8), H(8),
			RoundedSm(), BgTransparent(), Border(Number(0)), TextColor(TokenInkSoft), CursorPointer(),
			Hover(BgColor(TokenSurfaceTint), TextColor(TokenInk)),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
			Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
			hiddenWhileHidden,
		),
		PartStyle(partClearTrigger,
			JustifySelfStart(), BgTransparent(), Border(Number(0)), CssP(0),
			TextColor(TokenInkSoft), Underline(), CursorPointer(),
			Hover(TextColor(TokenInk)),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
			Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
			hiddenWhileHidden,
		),
		PartStyle(partItemTemplate, Hidden()),
		PartStyle(partLiveRegion, SrOnly(), OverflowHidden()),
	),
)
