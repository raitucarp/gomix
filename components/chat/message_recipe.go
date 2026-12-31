package chat

// messageRecipe is a message's default look. Apps can extend it.
var messageRecipe = NewRecipe("chat-message",
	RecipeBase(
		RootStyle(Flex(), Gap(3), MinW(0), TextColor(TokenInk)),
		PartStyle(partAvatar, Flex(), FlexNone(), Is(SelectorParam(laterInGroup), Invisible())),
		PartStyle(partBody, Flex(), FlexCol(), ItemsStart(), Gap(1), MinW(0), MaxWBy(Percent(80))),
		PartStyle(partHeader,
			Flex(), ItemsBaseline(), Gap(2), TextXs(), TextColor(TokenInkSoft),
			Is(SelectorParam(laterInGroup), SrOnly()),
		),
		PartStyle(partAuthor, FontSemibold(), TextColor(TokenInk)),
		PartStyle(partTime, TabularNums()),
		PartStyle(partContent, MaxWFull(), WrapBreakWord(), WhitespacePreWrap()),
		PartStyle(partFooter, Flex(), ItemsCenter(), Gap(2), TextXs(), TextColor(TokenInkSoft)),
		PartStyle(partStatus,
			InlineFlex(), ItemsCenter(),
			CssData(SelectorParam("status=read"), TextColor(TokenPaletteInk)),
			CssData(SelectorParam("status=failed"), TextColor(TokenInkError)),
		),
		PartStyle(partStatusLabel, SrOnly()),
	),

	RecipeVariant(keyDirection, string(incoming)),
	RecipeVariant(keyDirection, string(outgoing),
		RootStyle(FlexRowReverse()),
		PartStyle(partBody, ItemsEnd()),
	),

	RecipeVariant(KeyVariant, string(Bubble),
		RootStyle(ItemsEnd()),
		PartStyle(partContent, Rounded2xl(), BgColor(TokenSurfaceTint)),
	),
	RecipeVariant(KeyVariant, string(Plain),
		RootStyle(ItemsStart()),
	),

	RecipeVariant(KeySize, string(SizeSm), RootStyle(TextSm()), PartStyle(partContent, Px(3), PyBy(Rem(0.375)))),
	RecipeVariant(KeySize, string(SizeMd), RootStyle(TextSm()), PartStyle(partContent, Px(4), Py(2))),
	RecipeVariant(KeySize, string(SizeLg), RootStyle(TextBase()), PartStyle(partContent, Px(5), PyBy(Rem(0.625)))),

	// The reader's own bubbles take the palette's colour, and each bubble
	// points at its author's side with a sharper bottom corner.
	RecipeCompound(map[VariantKey]string{KeyVariant: string(Bubble), keyDirection: string(incoming)},
		PartStyle(partContent, RoundedEs(Rem(0.25))),
	),
	RecipeCompound(map[VariantKey]string{KeyVariant: string(Bubble), keyDirection: string(outgoing)},
		PartStyle(partContent, RoundedEe(Rem(0.25)), BgColor(TokenPaletteFill), TextColor(TokenPaletteOnFill)),
	),
	// Plain messages all start at the same edge, without padding.
	RecipeCompound(map[VariantKey]string{KeyVariant: string(Plain)},
		PartStyle(partContent, CssP(0)),
	),
	RecipeCompound(map[VariantKey]string{KeyVariant: string(Plain), keyDirection: string(outgoing)},
		RootStyle(FlexRow()),
		PartStyle(partBody, ItemsStart()),
	),

	RecipeDefault(keyDirection, string(incoming)),
	RecipeDefault(KeyVariant, string(Bubble)),
	RecipeDefault(KeySize, string(SizeMd)),

	RecipeStylesheet(messageStylesheet),
)

// laterInGroup matches what is inside every message of a group but the
// first: their avatar and author are already shown above them.
const laterInGroup = "[data-scope=chat-message-group] > [data-scope=chat-message] ~ [data-scope=chat-message] *"
