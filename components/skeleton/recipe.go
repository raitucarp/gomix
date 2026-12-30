package skeleton

// recipe is the skeleton's default look. Apps can extend it.
var recipe = NewRecipe("skeleton",
	RecipeBase(
		RootStyle(CssData(SelectorParam("loading"),
			RoundedSm(), TextTransparent(), PointerEventsNone(), SelectNone(), BgColor(TokenSurfaceStrong),
			DirectChildren(Invisible()),
		)),
		PartStyle(partCircle, FlexNone(), Rounded(Literal("9999px")), BgColor(TokenSurfaceStrong)),
		PartStyle(partText, Flex(), FlexCol(), Gap(2), WFull()),
		PartStyle(partLine, H(4), WFull(), RoundedSm(), BgColor(TokenSurfaceStrong), Last(WBy(Percent(80)))),
	),

	RecipeVariant(KeyVariant, string(Pulse), placeholders(AnimatePulse())...),
	RecipeVariant(KeyVariant, string(Shine)),
	RecipeVariant(KeyVariant, string(Still), placeholders(AnimateNone())...),

	RecipeVariant(KeySize, string(SizeXs), PartStyle(partCircle, W(6), H(6))),
	RecipeVariant(KeySize, string(SizeSm), PartStyle(partCircle, W(8), H(8))),
	RecipeVariant(KeySize, string(SizeMd), PartStyle(partCircle, W(10), H(10))),
	RecipeVariant(KeySize, string(SizeLg), PartStyle(partCircle, W(12), H(12))),
	RecipeVariant(KeySize, string(SizeXl), PartStyle(partCircle, W(16), H(16))),

	RecipeDefault(KeyVariant, string(Pulse)),

	RecipeStylesheet(stylesheet),
)

// placeholders styles every loading placeholder: a box still loading, a
// circle and each line of text.
func placeholders(props ...ApplyProp) []PartProps {
	return []PartProps{
		RootStyle(CssData(append([]ApplyProp{SelectorParam("loading")}, props...)...)),
		PartStyle(partCircle, props...),
		PartStyle(partLine, props...),
	}
}
