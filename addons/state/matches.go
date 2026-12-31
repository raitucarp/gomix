package state

import (
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
)

// MatchCase is a component shown while its option is chosen.
type MatchCase[Option comparable] struct {
	option    Option
	component components.IsComponent
}

// Case shows component while option is chosen. The option's type is the
// choice's, so a case for another set of options does not compile.
func Case[Option comparable](option Option, component components.IsComponent) MatchCase[Option] {
	return MatchCase[Option]{option: option, component: component}
}

// Matching is a choice's cases, for Matches.
type Matching[Option comparable] struct {
	choice    *ChoiceValue[Option]
	cases     []MatchCase[Option]
	otherwise components.IsComponent
}

// Cases gives each option the component shown while it is chosen.
func (choice *ChoiceValue[Option]) Cases(cases ...MatchCase[Option]) *Matching[Option] {
	return &Matching[Option]{choice: choice, cases: cases}
}

// Otherwise is shown while no case's option is chosen.
func (matching *Matching[Option]) Otherwise(component components.IsComponent) *Matching[Option] {
	matching.otherwise = component
	return matching
}

// Matcher is a choice's cases, made with Cases.
type Matcher interface {
	branches() []branch
}

// branch is a component and the test that shows it.
type branch struct {
	component components.IsComponent
	test      hyperscript.Expression
}

func (matching *Matching[Option]) branches() []branch {
	branches := make([]branch, 0, len(matching.cases)+1)
	var anyCase hyperscript.Value
	startsMatched := false
	for index, matchCase := range matching.cases {
		test := matching.choice.Is(matchCase.option)
		branches = append(branches, branch{component: matchCase.component, test: test})
		startsMatched = startsMatched || matchCase.option == matching.choice.initial
		if index == 0 {
			anyCase = test.(condition).Value
		} else {
			anyCase = anyCase.Or(test.(condition).Value)
		}
	}
	if matching.otherwise != nil {
		test := hyperscript.Expression(condition{Value: hyperscript.Boolean(true), starting: true})
		if len(matching.cases) > 0 {
			test = condition{Value: hyperscript.Not(anyCase), starting: !startsMatched}
		}
		branches = append(branches, branch{component: matching.otherwise, test: test})
	}
	return branches
}

// Matches gives the component one child for each case, and shows only
// the one whose option is chosen, or Otherwise's when none is. Every
// branch is on the page from the start, so switching is instant, and the
// server writes the starting branch shown and the others hidden. Each
// branch must be one element, which carries the hidden attribute.
func (reactions *Reactions) Matches(matching Matcher) *Reactions {
	for _, branch := range matching.branches() {
		requireElement(branch.component, "a branch of Matches")
		reactions.Element().Children(State(branch.component).ShowsWhen(branch.test).Element())
	}
	return reactions
}
