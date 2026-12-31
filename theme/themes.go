package theme

import (
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/raitucarp/gomix/constants"
)

type Namespace = constants.ThemeNamespace

const Color = constants.ThemeColor
const Font = constants.ThemeFont
const Text = constants.ThemeText
const FontWeight = constants.ThemeFontWeight
const Tracking = constants.ThemeTracking
const Leading = constants.ThemeLeading
const Breakpoint = constants.ThemeBreakpoint
const Container = constants.ThemeContainer
const Spacing = constants.ThemeSpacing
const Radius = constants.ThemeRadius
const Shadow = constants.ThemeShadow
const InsetShadow = constants.ThemeInsetShadow
const DropShadow = constants.ThemeDropShadow
const TextShadow = constants.ThemeTextShadow
const Blur = constants.ThemeBlur
const Perspective = constants.ThemePerspective
const Aspect = constants.ThemeAspect
const Ease = constants.ThemeEase
const Animate = constants.ThemeAnimate
const Custom = constants.ThemeCustom

type UtilityClass map[string]string

func (u *UtilityClass) Value(class string) string {
	return (*u)[class]
}

type Variables map[Namespace]UtilityClass

// ToCSSVariables maps every variable to its CSS custom property name. When a
// namespaced variable and a Custom one produce the same name (e.g. the
// "font" namespace's "sans" and Custom "font-sans"), the Custom value wins,
// so explicitly named tokens such as a preset's are never silently dropped.
func (v *Variables) ToCSSVariables() (vars map[string]string) {
	vars = make(map[string]string)

	namespaces := make([]Namespace, 0, len(*v))
	for namespace := range *v {
		namespaces = append(namespaces, namespace)
	}
	sort.Slice(namespaces, func(i, j int) bool {
		if (namespaces[i] == Custom) != (namespaces[j] == Custom) {
			return namespaces[j] == Custom
		}
		return namespaces[i] < namespaces[j]
	})

	for _, namespace := range namespaces {
		class := (*v)[namespace]
		for key, value := range class {
			if namespace == Custom {
				varName := fmt.Sprintf("--%s",
					key,
				)
				vars[varName] = value
			} else {
				varNameParts := []string{string(namespace)}
				if key != "" {
					varNameParts = append(varNameParts, key)
				}
				varName := strings.Join(varNameParts, "-")
				varName = fmt.Sprintf("--%s", varName)
				vars[varName] = value
			}
		}
	}
	return
}

type Theme struct {
	name       string
	variables  Variables
	keyframes  map[string]string
	conditions map[string]*conditionalTokens
	properties []customProperty
}

// conditionalTokens are variables and keyframes that apply only inside an
// at-rule condition such as "@media (prefers-color-scheme: dark)" or
// "@supports (...)".
type conditionalTokens struct {
	variables Variables
	keyframes map[string]string
}

// DarkMode is the condition used for dark-mode tokens.
const DarkMode = "@media (prefers-color-scheme: dark)"

// Name returns the name the theme was created with.
func (t *Theme) Name() string {
	return t.name
}

// RawCSS renders the theme as CSS: its variables on :root, dark-mode
// overrides under prefers-color-scheme, and its keyframes. Output is sorted
// so the same theme always renders the same CSS.
func (t *Theme) RawCSS() string {
	css := []string{fmt.Sprintf(":root{%s}", declarations(t.variables))}
	css = append(css, keyframeRules(t.keyframes)...)

	conditions := make([]string, 0, len(t.conditions))
	for condition := range t.conditions {
		conditions = append(conditions, condition)
	}
	sort.Strings(conditions)
	for _, condition := range conditions {
		tokens := t.conditions[condition]
		if condition == DarkMode && len(tokens.variables) > 0 {
			// Dark variables also follow a colour scheme the page picks;
			// keyframes cannot be scoped, so they stay under the media query.
			variables := declarations(tokens.variables)
			css = append(css, DarkModeCSS(func(scope DarkModeScope) string {
				return scope(":root") + "{" + variables + "}"
			}))
			if len(tokens.keyframes) > 0 {
				css = append(css, condition+"{"+strings.Join(keyframeRules(tokens.keyframes), "")+"}")
			}
			continue
		}
		inner := []string{}
		if len(tokens.variables) > 0 {
			inner = append(inner, fmt.Sprintf(":root{%s}", declarations(tokens.variables)))
		}
		inner = append(inner, keyframeRules(tokens.keyframes)...)
		css = append(css, fmt.Sprintf("%s{%s}", condition, strings.Join(inner, "")))
	}

	return strings.Join(css, "\n")
}

func declarations(variables Variables) string {
	all := []string{}
	for key, value := range variables.ToCSSVariables() {
		all = append(all, key+":"+value)
	}
	sort.Strings(all)
	return strings.Join(all, ";")
}

type customProperty struct {
	name         string
	inherits     bool
	initialValue any
}

func (t *Theme) UseVarKey(namespace Namespace, class string) string {
	return fmt.Sprintf("var(%s)", t.VarKey(namespace, class))

}

func (t *Theme) VarKey(namespace Namespace, class string) string {
	if namespace == Custom {
		return fmt.Sprintf("--%s",
			class,
		)
	}

	// An empty class names the namespace variable itself (e.g. --spacing),
	// matching how ToCSSVariables emits it.
	if class == "" {
		return fmt.Sprintf("--%s", namespace)
	}

	varName := strings.Join([]string{string(namespace), class}, "-")

	return fmt.Sprintf("--%s", varName)
}

func (t *Theme) AddVariable(namespace Namespace, class string, value string) {

	if t.variables[namespace] == nil {
		t.variables[namespace] = map[string]string{}
	}

	t.variables[namespace][class] = value
}

// AddConditionalVariable sets a variable that applies only inside the given
// at-rule condition, e.g. "@supports (color: oklch(0 0 0))".
func (t *Theme) AddConditionalVariable(condition string, namespace Namespace, class string, value string) {
	tokens := t.condition(condition)
	if tokens.variables[namespace] == nil {
		tokens.variables[namespace] = map[string]string{}
	}
	tokens.variables[namespace][class] = value
}

// AddDarkVariable sets a variable's value for dark mode
// (prefers-color-scheme: dark), overriding its light value.
func (t *Theme) AddDarkVariable(namespace Namespace, class string, value string) {
	t.AddConditionalVariable(DarkMode, namespace, class, value)
}

func (t *Theme) condition(condition string) *conditionalTokens {
	if t.conditions == nil {
		t.conditions = map[string]*conditionalTokens{}
	}
	tokens := t.conditions[condition]
	if tokens == nil {
		tokens = &conditionalTokens{variables: Variables{}, keyframes: map[string]string{}}
		t.conditions[condition] = tokens
	}
	return tokens
}

func (t *Theme) AddKeyframe(name string, value string) {
	t.keyframes[name] = value
}

// AddConditionalKeyframe defines a keyframes rule that applies only inside
// the given at-rule condition, replacing the rule of the same name there.
func (t *Theme) AddConditionalKeyframe(condition string, name string, value string) {
	t.condition(condition).keyframes[name] = value
}

// AddDarkKeyframe defines a keyframes rule used in dark mode instead of the
// light rule of the same name.
func (t *Theme) AddDarkKeyframe(name string, value string) {
	t.AddConditionalKeyframe(DarkMode, name, value)
}

// Variable sets a theme variable. With the Custom namespace the class is the
// full variable name without the leading dashes (Variable(Custom, "gray-5",
// v) emits --gray-5).
func Variable(namespace Namespace, class string, value string) ThemeParam {
	return func(t *Theme) {
		t.AddVariable(namespace, class, value)
	}
}

// DarkVariable sets a variable's dark-mode value; see AddDarkVariable.
func DarkVariable(namespace Namespace, class string, value string) ThemeParam {
	return func(t *Theme) {
		t.AddDarkVariable(namespace, class, value)
	}
}

// ConditionalVariable sets a variable inside an at-rule condition; see
// AddConditionalVariable.
func ConditionalVariable(condition string, namespace Namespace, class string, value string) ThemeParam {
	return func(t *Theme) {
		t.AddConditionalVariable(condition, namespace, class, value)
	}
}

// ConditionalKeyframe defines a keyframes rule inside an at-rule condition;
// see AddConditionalKeyframe.
func ConditionalKeyframe(condition string, name string, value string) ThemeParam {
	return func(t *Theme) {
		t.AddConditionalKeyframe(condition, name, value)
	}
}

// Extend returns a copy of t with params applied on top, so presets can be
// layered without changing the original: theme.Extend(theme.Default,
// openprops.Params()...).
func Extend(t *Theme, params ...ThemeParam) *Theme {
	extended := t.Clone()
	for _, p := range params {
		p(extended)
	}
	return extended
}

// Clone returns a deep copy of the theme.
func (t *Theme) Clone() *Theme {
	clone := &Theme{
		name:       t.name,
		variables:  cloneVariables(t.variables),
		keyframes:  maps.Clone(t.keyframes),
		properties: append([]customProperty(nil), t.properties...),
	}
	if clone.keyframes == nil {
		clone.keyframes = map[string]string{}
	}
	for condition, tokens := range t.conditions {
		c := clone.condition(condition)
		c.variables = cloneVariables(tokens.variables)
		c.keyframes = maps.Clone(tokens.keyframes)
	}
	return clone
}

func cloneVariables(variables Variables) Variables {
	if variables == nil {
		return nil
	}
	clone := make(Variables, len(variables))
	for namespace, classes := range variables {
		clone[namespace] = make(UtilityClass, len(classes))
		for class, value := range classes {
			clone[namespace][class] = value
		}
	}
	return clone
}

type ThemeParam func(t *Theme)

func CreateTheme(name string, params ...ThemeParam) *Theme {
	theme := &Theme{name: name, variables: Variables{}, keyframes: make(map[string]string)}
	for _, p := range params {
		p(theme)
	}
	return theme
}

func keyframeRules(keyframes map[string]string) []string {
	names := make([]string, 0, len(keyframes))
	for name := range keyframes {
		names = append(names, name)
	}
	sort.Strings(names)

	rules := make([]string, 0, len(names))
	for _, name := range names {
		rules = append(rules, fmt.Sprintf("@keyframes %s{%s}", name, keyframes[name]))
	}
	return rules
}
