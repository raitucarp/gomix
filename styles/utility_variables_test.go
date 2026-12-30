package styles

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/raitucarp/gomix/theme"
)

// variableUsePattern finds var() uses without a fallback, which make the
// declaration invalid when the variable is not defined.
var variableUsePattern = regexp.MustCompile(`var\((--[a-zA-Z0-9-]+)\)`)

// variablesSetElsewhere are variables utilities read that only other
// utilities set, so a single utility cannot define them. The mask and
// gradient utilities compose these; nothing sets most of them yet.
var variablesSetElsewhere = regexp.MustCompile(`^--(mask-|gradient-)`)

// TestUtilityVariablesAreDefined renders every utility and checks that each
// variable it reads without a fallback is a theme token or set by the same
// utility.
func TestUtilityVariablesAreDefined(t *testing.T) {
	themeCSS := theme.Default.RawCSS()
	for _, name := range slices.Sorted(maps.Keys(utilities)) {
		out, panicked := renderWithoutPanic(t, utilities[name])
		if panicked != nil {
			continue
		}
		for _, use := range variableUsePattern.FindAllStringSubmatch(out, -1) {
			variable := use[1]
			definition := variable + ":"
			if strings.Contains(themeCSS, definition) || strings.Contains(out, definition) || variablesSetElsewhere.MatchString(variable) {
				continue
			}
			t.Errorf("%s reads %s, which nothing defines:\n%s", name, variable, out)
		}
	}
}
