package site

import (
	"fmt"
	"sort"
	"strings"
)

// RuleSet writes the CSS that utilities give an element with the site's
// theme, as a stylesheet would hold it: a rule for the selector with each
// declaration on a line of its own, then a rule for each variant, such as
// a media query or a hover state, wrapped and indented.
func RuleSet(selector string, utilities ...ApplyProp) string {
	byVariant := ApplyStyle(siteTheme, utilities...)
	plain := plainVariant()
	variants := make([]string, 0, len(byVariant))
	for variant, properties := range byVariant {
		if len(properties) > 0 && string(variant) != plain {
			variants = append(variants, string(variant))
		}
	}
	sort.Strings(variants)
	var rules []string
	if properties := byVariant[StyleVariant(plain)]; len(properties) > 0 {
		rules = append(rules, indentRule(selector+" {\n"+declarationLines(properties)+"}"))
	}
	for _, variant := range variants {
		body := declarationLines(byVariant[StyleVariant(variant)])
		var rule string
		if strings.Contains(variant, "&") {
			rule = fmt.Sprintf(strings.ReplaceAll(variant, "&", selector), "\n"+body)
		} else {
			rule = fmt.Sprintf(variant, selector+" {\n"+body+"}")
		}
		rules = append(rules, indentRule(rule))
	}
	return strings.Join(rules, "\n")
}

// declarationLines writes properties one a line, sorted, each ending in a
// semicolon and a newline.
func declarationLines(properties Props) string {
	names := make([]string, 0, len(properties))
	for property := range properties {
		names = append(names, string(property))
	}
	sort.Strings(names)
	var builder strings.Builder
	for _, name := range names {
		builder.WriteString(name + ": " + properties[Prop(name)] + ";\n")
	}
	return builder.String()
}

// indentRule lays a rule out one statement a line, indented by depth:
// every brace opens or closes a level.
func indentRule(rule string) string {
	rule = strings.NewReplacer("{ ", "{\n", " }", "\n}", "}", "}\n").Replace(rule)
	var lines []string
	depth := 0
	for _, line := range strings.Split(rule, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "}") {
			depth--
		}
		if depth < 0 {
			depth = 0
		}
		lines = append(lines, strings.Repeat("  ", depth)+line)
		if strings.HasSuffix(line, "{") {
			depth++
		}
	}
	return strings.Join(lines, "\n")
}
