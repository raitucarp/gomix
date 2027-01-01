package stretched_link

import (
	"regexp"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// invalidDeclaration finds declarations a styles utility left without a
// valid value: an empty one, or a length with its unit twice.
var invalidDeclaration = regexp.MustCompile(`:[;}]|pxpx|calc\(\s*\*`)

// checkRecipeCSS checks that every rule of the recipe parses and has no
// invalid declaration, and that the CSS mentions each of wants.
func checkRecipeCSS(t *testing.T, wants ...string) {
	t.Helper()
	rules := recipe.CSS(theme.Default)
	for _, rule := range rules {
		parser := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := parser.Next()
			if grammar == css.ErrorGrammar {
				if err := parser.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
		if invalidDeclaration.MatchString(rule) {
			t.Errorf("invalid declaration in %q", rule)
		}
	}
	all := strings.Join(rules, "\n")
	for _, want := range wants {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}
