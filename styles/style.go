package styles

import (
	"fmt"
	"maps"
	"strings"

	"github.com/raitucarp/gomix/constants"
	"github.com/raitucarp/gomix/theme"
)

const themeColor = constants.ThemeColor
const themeFont = constants.ThemeFont
const themeText = constants.ThemeText
const themeFontWeight = constants.ThemeFontWeight
const themeTracking = constants.ThemeTracking
const themeLeading = constants.ThemeLeading
const themeBreakpoint = constants.ThemeBreakpoint
const themeContainer = constants.ThemeContainer
const themeSpacing = constants.ThemeSpacing
const themeRadius = constants.ThemeRadius
const themeShadow = constants.ThemeShadow
const themeInsetShadow = constants.ThemeInsetShadow
const themeDropShadow = constants.ThemeDropShadow
const themeTextShadow = constants.ThemeTextShadow
const themeBlur = constants.ThemeBlur
const themePerspective = constants.ThemePerspective
const themeAspect = constants.ThemeAspect
const themeEase = constants.ThemeEase
const themeAnimate = constants.ThemeAnimate
const themeCustom = constants.ThemeCustom

type Properties map[string]string

func (p *Properties) StyleProp() {}
func (p *Properties) GetProps() map[string]string {
	return *p
}
func (p *Properties) Variant() StyleVariant {
	return defaultVar
}
func (p *Properties) Kind() kind {
	return kindProps
}

type Props map[Prop]string

type Style struct {
	props   Props
	variant StyleVariant
	theme   *theme.Theme
}

func (s *Style) addProp(prop Prop, value string) {
	s.props[prop] = value
}

type kind string

const (
	kindProps          kind = "props"
	kindVariant        kind = "variant"
	kindSelectorParams kind = "selector-params"
)

type ApplyProp func(s *Style) StyleProp
type StyleProp interface {
	StyleProp()
	GetProps() map[string]string
	Kind() kind
	Variant() StyleVariant
}

type atRules struct {
	name   string
	params []string
	prop   Prop
}

// String renders the at-rule as a scoped property key; see routeScopedProps.
func (r atRules) String() string {
	return fmt.Sprintf("@%s (%s)%s%s", r.name, strings.Join(r.params, ", "), scopeSeparator, r.prop)
}

func mediaQueryProp(prop Prop, params ...string) atRules {
	return atRules{name: "media", params: params, prop: prop}
}

func CSSProperty(property string, value string) ApplyProp {
	return func(s *Style) StyleProp {
		return &Properties{
			property: value,
		}
	}
}

func ApplyStyle(styleTheme *theme.Theme, props ...ApplyProp) map[StyleVariant]Props {
	defaultStyle := &Style{
		props:   make(Props),
		variant: defaultVar,
		theme:   styleTheme,
	}

	allStyles := map[StyleVariant]Props{}

	// Each style is made once: making one builds its properties, and its
	// variant's, afresh, and depends on the theme alone.
	applied := make([]StyleProp, len(props))
	for index, p := range props {
		applied[index] = p(defaultStyle)
	}

	for _, prop := range applied {
		if prop.Kind() == kindProps {
			for key, value := range prop.GetProps() {
				defaultStyle.addProp(Prop(key), value)
			}
		}
	}

	allStyles[defaultVar] = defaultStyle.props

	for _, prop := range applied {
		if prop.Kind() != kindVariant {
			continue
		}

		variant := prop.Variant()
		if allStyles[variant] == nil {
			allStyles[variant] = make(Props)
		}

		for key, value := range prop.GetProps() {
			allStyles[variant][Prop(key)] = value
		}

		if vChild, ok := prop.(*variantOf); ok {
			for name, props := range combinedVariants(vChild) {
				if allStyles[name] == nil {
					allStyles[name] = make(Props)
				}
				maps.Copy(allStyles[name], props)
			}
		}
	}

	routeScopedProps(allStyles)
	return allStyles
}
