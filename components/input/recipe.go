package input

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// recipe is the input's default look. Apps can extend it.
var recipe = ui.NewRecipe("input", recipeOptions()...)

// sizeStyles are the height, padding and text size of each size.
var sizeStyles = map[Size][]styles.ApplyProp{
	SizeXs: {styles.H(8), styles.Px(2), styles.TextXs()},
	SizeSm: {styles.H(9), styles.Px(3), styles.TextSm()},
	SizeMd: {styles.H(10), styles.Px(3), styles.TextSm()},
	SizeLg: {styles.H(11), styles.Px(4), styles.TextBase()},
	SizeXl: {styles.H(12), styles.Px(4), styles.TextLg()},
}

// addonTextSizes are the addon text sizes that match each input size.
var addonTextSizes = map[Size]styles.ApplyProp{
	SizeXs: styles.TextXs(), SizeSm: styles.TextSm(), SizeMd: styles.TextSm(), SizeLg: styles.TextBase(), SizeXl: styles.TextLg(),
}

// groupSelector selects an input group whose input has data-<key>=value.
func groupSelector(key ui.VariantKey, value string) styles.ApplyProp {
	return styles.SelectorParam(".gomix-input__group:has(.gomix-input[data-" + string(key) + `="` + value + `"])`)
}

// addonWhen styles the addons of groups whose input has data-<key>=value,
// so addons follow the look and size of their input.
func addonWhen(key ui.VariantKey, value string, props ...styles.ApplyProp) ui.PartProps {
	return ui.PartStyle(partAddon, styles.In(append([]styles.ApplyProp{groupSelector(key, value)}, props...)...))
}

func recipeOptions() []ui.RecipeOption {
	options := []ui.RecipeOption{
		ui.RecipeBase(
			ui.RootStyle(
				styles.BoxBorder(), styles.WFull(), styles.MinW(0), styles.Relative(), styles.AppearanceNone(), styles.RoundedMd(),
				styles.TextColor(ui.TokenInk), styles.TransitionColors(),
				styles.Placeholder(styles.TextColor(ui.TokenInkFaint)),
				styles.Data(styles.SelectorParam("attached-start"), styles.RoundedSNone()),
				styles.Data(styles.SelectorParam("attached-end"), styles.RoundedENone()),
			),
			ui.PartStyle(partGroup, styles.Flex(), styles.ItemsStretch(), styles.WFull(), styles.Relative(), styles.Z(0)),
			ui.PartStyle(partControl, styles.Relative(), styles.Flex(), styles.ItemsCenter(), styles.Grow(), styles.MinW(0)),
			ui.PartStyle(partStartElement,
				styles.Absolute(), styles.InsetY(0), styles.Start(0), styles.Z(2), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(),
				// Clicks go through to the input, unless the element holds a
				// button or a link.
				styles.W(10), styles.TextColor(ui.TokenInkSoft),
				styles.Is(styles.SelectorParam(":not(:has(button, a))"), styles.PointerEventsNone()),
			),
			ui.PartStyle(partEndElement,
				styles.Absolute(), styles.InsetY(0), styles.End(0), styles.Z(2), styles.Flex(), styles.ItemsCenter(), styles.JustifyCenter(),
				// Clicks go through to the input, unless the element holds a
				// button or a link.
				styles.W(10), styles.TextColor(ui.TokenInkSoft),
				styles.Is(styles.SelectorParam(":not(:has(button, a))"), styles.PointerEventsNone()),
			),
			ui.PartStyle(partAddon,
				styles.Flex(), styles.ItemsCenter(), styles.FlexNone(), styles.Px(3), styles.RoundedMd(), styles.WhitespaceNowrap(),
				styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgColor(ui.TokenSurfaceTint), styles.TextColor(ui.TokenInkSoft),
				styles.Data(styles.SelectorParam("side=start"), styles.RoundedENone(), styles.BorderE(value.Number(0))),
				styles.Data(styles.SelectorParam("side=end"), styles.RoundedSNone(), styles.BorderS(value.Number(0))),
			),
			addonWhen(ui.KeyVariant, string(Subtle), styles.BorderColor(ui.TokenSurfaceStrong), styles.BgColor(ui.TokenSurfaceStrong)),
			addonWhen(ui.KeyVariant, string(Flushed), styles.BorderT(value.Number(0)), styles.BorderX(value.Number(0)), styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.BgTransparent()),
		),
	}

	// Sizes come before variants, so the flushed variant's zero padding
	// wins over a size's padding.
	for _, size := range sizes {
		options = append(options,
			ui.RecipeVariant(ui.KeySize, string(size), ui.RootStyle(sizeStyles[size]...)),
			ui.RecipeBase(addonWhen(ui.KeySize, string(size), addonTextSizes[size])),
		)
	}

	return append(options,
		ui.RecipeVariant(ui.KeyVariant, string(Outline),
			ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenEdge), styles.BgTransparent()),
		),
		ui.RecipeVariant(ui.KeyVariant, string(Subtle),
			ui.RootStyle(styles.Border(), styles.BorderColor(ui.TokenSurfaceTint), styles.BgColor(ui.TokenSurfaceTint)),
		),
		ui.RecipeVariant(ui.KeyVariant, string(Flushed),
			ui.RootStyle(
				styles.BorderT(value.Number(0)), styles.BorderX(value.Number(0)), styles.BorderB(), styles.BorderColor(ui.TokenEdge), styles.RoundedNone(), styles.Px(0), styles.BgTransparent(),
				styles.FocusVisible(styles.OutlineNone(), styles.BorderColor(ui.TokenPaletteHalo)),
			),
		),

		// States and room for start and end elements, applied after every
		// variant so they win over the variants' borders and padding.
		ui.RecipeCompound(map[ui.VariantKey]string{},
			ui.RootStyle(
				styles.FocusVisible(styles.OutlineSolid(), ui.OutlineWidth(1), styles.OutlineColor(ui.TokenPaletteHalo), styles.BorderColor(ui.TokenPaletteHalo), styles.Z(1)),
				ui.StateInvalid(styles.BorderColor(ui.TokenEdgeError), styles.FocusVisible(styles.OutlineColor(ui.TokenEdgeError))),
				ui.StateDisabled(styles.Opacity(value.Number(0.5)), styles.CursorNotAllowed()),
				styles.Data(styles.SelectorParam("start-element"), styles.Ps(10)),
				styles.Data(styles.SelectorParam("end-element"), styles.Pe(10)),
			),
		),

		ui.RecipeDefault(ui.KeyVariant, string(Outline)),
		ui.RecipeDefault(ui.KeySize, string(SizeMd)),
	)
}
