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
	// doubledUnitPattern finds a unit written twice or after a quoted
	// number, as in "2pxpx" or `"2px"px`.
	doubledUnitPattern = regexp.MustCompile(`(\d|")(px|rem|em|ms|s|deg|turn|%)(px|rem|em|ms|s|deg|turn|%)\b|"(px|rem|em|ms|deg)\b`)
)

// TestUtilitiesProduceValidCSS renders every utility listed in
// utilities_test.go (go generate ./styles) and checks the CSS.
func TestUtilitiesProduceValidCSS(t *testing.T) {
	if len(utilities) < 1000 {
		t.Fatalf("only %d utilities listed; run go generate ./styles", len(utilities))
	}
	for _, name := range slices.Sorted(maps.Keys(utilities)) {
		out, panicked := renderWithoutPanic(t, utilities[name])
		if panicked != nil {
			t.Errorf("%s: panics: %v", name, panicked)
			continue
		}
		for _, problem := range cssProblems(out) {
			// A CSS value given to a utility is written as is: whether it
			// suits the property is the caller's choice.
			if strings.Contains(name, "(value.") && strings.HasPrefix(problem, "not a keyword") {
				continue
			}
			t.Errorf("%s: %s\n%s", name, problem, out)
		}
	}
}

// renderWithoutPanic renders prop, returning what it panicked with, if it
// did, so one broken utility does not hide the rest.
func renderWithoutPanic(t *testing.T, prop ApplyProp) (out string, panicked any) {
	t.Helper()
	defer func() { panicked = recover() }()
	return renderCSS(t, ".c", prop), nil
}

// cssProblems lists what is wrong with a generated stylesheet.
func cssProblems(out string) []string {
	var problems []string
	if out == "" {
		return []string{"no CSS"}
	}
	for _, leftover := range []string{"%!", "...", "…", "<nil>", "%d", "%s", "%v", "&{"} {
		if strings.Contains(out, leftover) {
			problems = append(problems, "contains "+leftover)
		}
	}
	if strings.Count(out, "(") != strings.Count(out, ")") {
		problems = append(problems, "unbalanced parentheses")
	}
	if unit := doubledUnitPattern.FindString(out); unit != "" {
		problems = append(problems, "doubled unit: "+unit)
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
			case ok && strings.TrimSpace(val) == strings.TrimSpace(prop):
				problems = append(problems, "property name used as its value: "+decl)
			case ok:
				if word, unknown := unknownKeyword(strings.TrimSpace(prop), strings.TrimSpace(val)); unknown {
					problems = append(problems, "not a keyword of "+prop+": "+word)
				}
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
