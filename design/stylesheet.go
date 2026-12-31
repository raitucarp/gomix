package design

import (
	"maps"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
)

// rootScope is the scope of a design system that styles a whole page.
const rootScope = ":root"

// stylesheet writes the CSS that applies the design system inside scope,
// on a page styled with page: the variables page lacks or sets otherwise,
// roles, default palette and modes in the tokens layer, and, inside an
// element, the components' looks in the recipes layer.
func (definition *Definition) stylesheet(page *theme.Theme, scope string) string {
	definition.build()
	tokens := definition.tokenRules(page, scope, func(selector string) string { return selector }, false) +
		theme.DarkModeCSS(func(place theme.DarkModeScope) string {
			return definition.tokenRules(page, scope, place, true)
		})
	css := []string{"@layer " + components.LayerTokens + "{" + tokens + "}"}
	if scope != rootScope {
		var recipes []string
		for _, component := range definition.parts.components {
			recipes = append(recipes, component.recipe().CSSWithin(definition.theme, scope)...)
		}
		if len(recipes) > 0 {
			css = append(css, "@layer "+components.LayerRecipes+"{"+strings.Join(recipes, "\n")+"}")
		}
	}
	return strings.Join(css, "\n")
}

// tokenRules writes the rules of light or dark mode, each selector placed
// by place.
func (definition *Definition) tokenRules(page *theme.Theme, scope string, place func(string) string, dark bool) string {
	collected := definition.parts
	var props []styles.ApplyProp
	if dark {
		props = variableProps(changed(definition.theme.ConditionalVariables(theme.DarkMode), page.ConditionalVariables(theme.DarkMode)))
	} else {
		props = variableProps(changed(definition.theme.Variables(), page.Variables()))
	}
	props = append(props, collected.colorProps(dark)...)
	var css []string
	css = append(css, styles.Rules(page, place(scope), props...)...)
	css = append(css, collected.fillRules(page, scope, place)...)
	for _, mode := range collected.modes {
		var modeProps []styles.ApplyProp
		if !dark {
			modeProps = variableProps(theme.CreateTheme(mode.name, mode.parts.themeParams...).Variables())
		}
		modeProps = append(modeProps, mode.parts.colorProps(dark)...)
		css = append(css, styles.Rules(page, placeAll(place, modeSelector(scope, mode.name)), modeProps...)...)
		css = append(css, mode.parts.fillRules(page, scope, place)...)
	}
	return strings.Join(css, "")
}

// colorProps are the roles and the default palette's tokens, for light or
// dark mode.
func (collected parts) colorProps(dark bool) []styles.ApplyProp {
	var props []styles.ApplyProp
	for _, role := range collected.roles {
		props = append(props, styles.CSSProperty(role.token.Property(), role.value.in(dark)))
	}
	if collected.defaultPalette != "" {
		props = append(props, ui.PaletteTokens(collected.defaultPalette, dark)...)
		if collected.lightFill(collected.defaultPalette) {
			props = append(props, darkTextOnFill())
		}
	}
	return props
}

// fillRules make text dark on the solid fill of each light scale the
// parts made, wherever an element picks its palette.
func (collected parts) fillRules(page *theme.Theme, scope string, place func(string) string) []string {
	var css []string
	for _, scale := range collected.scales {
		if scale.lightFill {
			attribute := "[" + ui.PaletteAttribute + `="` + scale.name + `"]`
			css = append(css, styles.Rules(page, placeAll(place, []string{scope + attribute, scope + " " + attribute}), darkTextOnFill())...)
		}
	}
	return css
}

// lightFill says whether palette is a light scale the parts made.
func (collected parts) lightFill(palette ui.Palette) bool {
	for _, scale := range collected.scales {
		if scale.name == string(palette) {
			return scale.lightFill
		}
	}
	return false
}

// darkTextOnFill sets the text on a palette's solid fill to the darkest
// gray.
func darkTextOnFill() styles.ApplyProp {
	return styles.CSSProperty(ui.TokenPaletteOnFill.Property(), theme.Default.UseVarKey(theme.Color, "gray-950"))
}

// placeAll places each selector and joins them into a selector list.
func placeAll(place func(string) string, selectors []string) string {
	placed := make([]string, len(selectors))
	for index, selector := range selectors {
		placed[index] = place(selector)
	}
	return strings.Join(placed, ",")
}

// changed returns the variables of ours that theirs lacks or sets to
// another value.
func changed(ours theme.Variables, theirs theme.Variables) theme.Variables {
	difference := theme.Variables{}
	for namespace, classes := range ours {
		for class, value := range classes {
			if theirs[namespace][class] == value {
				continue
			}
			if difference[namespace] == nil {
				difference[namespace] = theme.UtilityClass{}
			}
			difference[namespace][class] = value
		}
	}
	return difference
}

// variableProps sets variables as custom properties, in a stable order.
func variableProps(variables theme.Variables) []styles.ApplyProp {
	var props []styles.ApplyProp
	for _, namespace := range slices.Sorted(maps.Keys(variables)) {
		for _, class := range slices.Sorted(maps.Keys(variables[namespace])) {
			props = append(props, styles.CSSProperty(theme.Default.VarKey(namespace, class), variables[namespace][class]))
		}
	}
	return props
}
