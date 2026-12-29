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
			MaxWFull(), TextColor(TokenFgMuted),
			In(enhanced, SrOnly(), OverflowHidden()), // SrOnly alone emits overflow:overflow
		),
		PartStyle(partLabel, FontMedium(), TextColor(TokenFg)),
		PartStyle(partDropzone,
			Flex(), FlexCol(), ItemsCenter(), JustifyCenter(), Gap(2), MinH(40), Px(6), Py(8),
			Border(ValuePx(2.0)), BorderDashed(), BorderColor(TokenBorder), RoundedLg(),
			BgColor(TokenBg), TextCenter(), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenBgSubtle)),
			In(inputFocused, BorderColor(TokenPaletteFocusRing), Shadow(focusRing)),
			CssData(SelectorParam("dragging"), BorderColor(TokenPaletteSolid), BgColor(TokenPaletteSubtle)),
			Is(invalid, BorderColor(TokenBorderError)),
			Is(disabled, Opacity(Number(0.5)), CursorNotAllowed(), Hover(BgColor(TokenBg))),
		),
		PartStyle(partDropzoneIcon, Flex(), TextColor(TokenFgMuted), Text2xl()),
		PartStyle(partDropzoneText, FontMedium(), TextColor(TokenFg)),
		PartStyle(partDropzoneHint, TextXs(), TextColor(TokenFgMuted)),
		PartStyle(partTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), Gap(2), H(9), Px(3), JustifySelfStart(),
			Border(), BorderColor(TokenBorder), RoundedMd(), BgColor(TokenBg),
			FontMedium(), TextColor(TokenFg), CursorPointer(), TransitionColors(),
			Hover(BgColor(TokenBgMuted)),
			In(inputFocused, Shadow(focusRing)),
			Is(disabled, Opacity(Number(0.5)), CursorNotAllowed()),
		),
		PartStyle(partItemGroup, Grid(), Gap(2), ListNone(), M(0), CssP(0), hiddenWhileHidden),
		PartStyle(partItem,
			Flex(), ItemsCenter(), Gap(3), CssP(3), MinW(0),
			Border(), BorderColor(TokenBorderSubtle), RoundedMd(), BgColor(TokenBg),
		),
		PartStyle(partItemPreview,
			Flex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(10), H(10),
			RoundedSm(), BgColor(TokenBgMuted), TextColor(TokenFgMuted), TextLg(), OverflowHidden(),
		),
		PartStyle(partItemPreviewIcon, Flex(), In(SelectorParam("[data-image]"), Hidden())),
		PartStyle(partItemPreviewImage, WFull(), HFull(), ObjectCover(), hiddenWhileHidden),
		PartStyle(partItemText, Grid(), MinW(0), Grow()),
		PartStyle(partItemName, Truncate(), FontMedium(), TextColor(TokenFg)),
		PartStyle(partItemSizeText, TextXs(), TextColor(TokenFgMuted)),
		PartStyle(partItemDeleteTrigger,
			InlineFlex(), ItemsCenter(), JustifyCenter(), FlexNone(), W(8), H(8),
			RoundedSm(), BgTransparent(), Border(Number(0)), TextColor(TokenFgMuted), CursorPointer(),
			Hover(BgColor(TokenBgMuted), TextColor(TokenFg)),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
			Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
			hiddenWhileHidden,
		),
		PartStyle(partClearTrigger,
			JustifySelfStart(), BgTransparent(), Border(Number(0)), CssP(0),
			TextColor(TokenFgMuted), Underline(), CursorPointer(),
			Hover(TextColor(TokenFg)),
			FocusVisible(OutlineNone(), Shadow(focusRing)),
			Disabled(CursorNotAllowed(), Opacity(Number(0.5))),
			hiddenWhileHidden,
		),
		PartStyle(partItemTemplate, Hidden()),
		PartStyle(partLiveRegion, SrOnly(), OverflowHidden()),
	),
)
