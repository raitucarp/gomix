package chat

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// messageRecipe is a message's default look. Apps can extend it.
var messageRecipe = ui.NewRecipe("chat-message",
	ui.RecipeBase(
		ui.RootStyle(styles.Flex(), styles.Gap(3), styles.MinW(0), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partAvatar, styles.Flex(), styles.FlexNone(), styles.Is(styles.SelectorParam(laterInGroup), styles.Invisible())),
		ui.PartStyle(partBody, styles.Flex(), styles.FlexCol(), styles.ItemsStart(), styles.Gap(1), styles.MinW(0), styles.MaxWBy(value.Percent(80))),
		ui.PartStyle(partHeader,
			styles.Flex(), styles.ItemsBaseline(), styles.Gap(2), styles.TextXs(), styles.TextColor(ui.TokenInkSoft),
			styles.Is(styles.SelectorParam(laterInGroup), styles.SrOnly()),
		),
		ui.PartStyle(partAuthor, styles.FontSemibold(), styles.TextColor(ui.TokenInk)),
		ui.PartStyle(partTime, styles.TabularNums()),
		ui.PartStyle(partContent, styles.MaxWFull(), styles.WrapBreakWord(), styles.WhitespacePreWrap()),
		ui.PartStyle(partFooter, styles.Flex(), styles.ItemsCenter(), styles.Gap(2), styles.TextXs(), styles.TextColor(ui.TokenInkSoft)),
		ui.PartStyle(partStatus,
			styles.InlineFlex(), styles.ItemsCenter(),
			styles.Data(styles.SelectorParam("status=read"), styles.TextColor(ui.TokenPaletteInk)),
			styles.Data(styles.SelectorParam("status=failed"), styles.TextColor(ui.TokenInkError)),
		),
		ui.PartStyle(partStatusLabel, styles.SrOnly()),
	),

	ui.RecipeVariant(keyDirection, string(incoming)),
	ui.RecipeVariant(keyDirection, string(outgoing),
		ui.RootStyle(styles.FlexRowReverse()),
		ui.PartStyle(partBody, styles.ItemsEnd()),
	),

	ui.RecipeVariant(ui.KeyVariant, string(Bubble),
		ui.RootStyle(styles.ItemsEnd()),
		ui.PartStyle(partContent, styles.Rounded2xl(), styles.BgColor(ui.TokenSurfaceTint)),
	),
	ui.RecipeVariant(ui.KeyVariant, string(Plain),
		ui.RootStyle(styles.ItemsStart()),
	),

	ui.RecipeVariant(ui.KeySize, string(SizeSm), ui.RootStyle(styles.TextSm()), ui.PartStyle(partContent, styles.Px(3), styles.PyBy(value.Rem(0.375)))),
	ui.RecipeVariant(ui.KeySize, string(SizeMd), ui.RootStyle(styles.TextSm()), ui.PartStyle(partContent, styles.Px(4), styles.Py(2))),
	ui.RecipeVariant(ui.KeySize, string(SizeLg), ui.RootStyle(styles.TextBase()), ui.PartStyle(partContent, styles.Px(5), styles.PyBy(value.Rem(0.625)))),

	// The reader's own bubbles take the palette's colour, and each bubble
	// points at its author's side with a sharper bottom corner.
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Bubble), keyDirection: string(incoming)},
		ui.PartStyle(partContent, styles.RoundedEs(value.Rem(0.25))),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Bubble), keyDirection: string(outgoing)},
		ui.PartStyle(partContent, styles.RoundedEe(value.Rem(0.25)), styles.BgColor(ui.TokenPaletteFill), styles.TextColor(ui.TokenPaletteOnFill)),
	),
	// Plain messages all start at the same edge, without padding.
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Plain)},
		ui.PartStyle(partContent, styles.P(0)),
	),
	ui.RecipeCompound(map[ui.VariantKey]string{ui.KeyVariant: string(Plain), keyDirection: string(outgoing)},
		ui.RootStyle(styles.FlexRow()),
		ui.PartStyle(partBody, styles.ItemsStart()),
	),

	ui.RecipeDefault(keyDirection, string(incoming)),
	ui.RecipeDefault(ui.KeyVariant, string(Bubble)),
	ui.RecipeDefault(ui.KeySize, string(SizeMd)),

	ui.RecipeStylesheet(messageStylesheet),
)

// laterInGroup matches what is inside every message of a group but the
// first: their avatar and author are already shown above them.
const laterInGroup = "[data-scope=chat-message-group] > [data-scope=chat-message] ~ [data-scope=chat-message] *"
