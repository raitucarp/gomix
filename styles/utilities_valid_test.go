package styles

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

var (
	declarationsPattern = regexp.MustCompile(`\{([^{}]*)\}`)
	propertyNamePattern = regexp.MustCompile(`^(--|-webkit-|-moz-)?[a-z][a-z0-9-]*$`)
)

// TestUtilitiesProduceValidCSS renders every utility listed in
// zz_utilities_test.go (go generate ./styles) and checks the CSS.
func TestUtilitiesProduceValidCSS(t *testing.T) {
	if len(utilities) < 1000 {
		t.Fatalf("only %d utilities listed; run go generate ./styles", len(utilities))
	}
	for _, name := range slices.Sorted(maps.Keys(utilities)) {
		out := renderCSS(t, ".c", utilities[name])
		for _, problem := range cssProblems(out) {
			t.Errorf("%s: %s\n%s", name, problem, out)
		}
	}
}

// cssProblems lists what is wrong with a generated stylesheet.
func cssProblems(out string) []string {
	var problems []string
	if out == "" {
		return []string{"no CSS"}
	}
	for _, leftover := range []string{"%!", "...", "…", "<nil>", "%d", "%s", "%v"} {
		if strings.Contains(out, leftover) {
			problems = append(problems, "contains "+leftover)
		}
	}
	if strings.Count(out, "(") != strings.Count(out, ")") {
		problems = append(problems, "unbalanced parentheses")
	}
	if operatorAfterCalc(out) {
		problems = append(problems, "operator outside calc()")
	}

	p := css.NewParser(parse.NewInputString(out), false)
	for {
		gt, _, _ := p.Next()
		if gt == css.ErrorGrammar {
			if err := p.Err(); err != nil && err.Error() != "EOF" {
				problems = append(problems, "parse error: "+err.Error())
			}
			break
		}
	}

	for _, m := range declarationsPattern.FindAllStringSubmatch(out, -1) {
		for _, decl := range strings.Split(m[1], ";") {
			prop, val, ok := strings.Cut(decl, ":")
			switch {
			case !ok && strings.TrimSpace(decl) != "":
				problems = append(problems, "declaration without a colon: "+decl)
			case ok && !propertyNamePattern.MatchString(prop):
				problems = append(problems, "invalid property name: "+prop)
			case ok && strings.TrimSpace(val) == "":
				problems = append(problems, "empty value for "+prop)
			}
		}
	}
	return problems
}

// operatorAfterCalc reports whether an arithmetic operator follows the
// closing parenthesis of a calc(), as in "calc(var(--spacing)) * 4".
func operatorAfterCalc(s string) bool {
	for i := 0; ; {
		start := strings.Index(s[i:], "calc(")
		if start < 0 {
			return false
		}
		j := i + start + len("calc(")
		for depth := 1; j < len(s) && depth > 0; j++ {
			switch s[j] {
			case '(':
				depth++
			case ')':
				depth--
			}
		}
		rest := strings.TrimLeft(s[j:], " ")
		if rest != "" && strings.ContainsRune("*/+-", rune(rest[0])) {
			return true
		}
		i = j
	}
}
