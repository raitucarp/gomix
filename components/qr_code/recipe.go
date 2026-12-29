package qr_code

// recipe is the QR code's default look: dark modules on a light ground in
// every theme, which every scanner reads. Apps can extend it.
var recipe = NewRecipe("qr-code",
	RecipeBase(
		RootStyle(Relative(), InlineFlex(), FlexNone(), BgWhite(), TextBlack(), MaxWFull()),
		PartStyle(partFrame, Block(), WFull(), HAuto(), FillCurrent()),
		PartStyle(partOverlay,
			Absolute(), Inset(0), Flex(), ItemsCenter(), JustifyCenter(), PointerEventsNone(),
			DirectChildren(BgWhite(), PBy(Rem(0.25)), RoundedMd()),
		),
		PartStyle(partDownloadTrigger,
			InlineFlex(), ItemsCenter(), Gap(2), TextSm(), FontMedium(), TextColor(TokenPaletteFg),
			Underline(), UnderlineOffset(2),
			FocusVisible(OutlineSolid(), OutlineColor(TokenPaletteFocusRing)),
		),
	),

	RecipeVariant(KeySize, string(Size2xs), RootStyle(W(10))),
	RecipeVariant(KeySize, string(SizeXs), RootStyle(W(16))),
	RecipeVariant(KeySize, string(SizeSm), RootStyle(W(20))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(W(28))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(W(40))),
	RecipeVariant(KeySize, string(SizeXl), RootStyle(W(52))),
	RecipeVariant(KeySize, string(Size2xl), RootStyle(W(64))),
	RecipeVariant(KeySize, string(SizeFull), RootStyle(WFull())),

	RecipeVariant(keyFill, fillPalette, RootStyle(TextColor(TokenPaletteSolid))),

	RecipeDefault(KeySize, string(SizeMd)),
)
