package state

import "github.com/raitucarp/gomix/addons/hyperscript"

// startingTruth is a condition whose starting truth the server knows, so
// it can write the page as it starts: a hidden part hidden, a removed part
// left out. The page then follows the condition as it changes.
type startingTruth interface {
	startsTrue() bool
}

// condition is an expression with the truth it starts with.
type condition struct {
	hyperscript.Value
	starting bool
}

func (condition condition) startsTrue() bool { return condition.starting }

// startsFalse is whether the server knows that test starts false. Any
// other expression may be true, so its part is written, to read well
// before the page starts.
func startsFalse(test hyperscript.Expression) bool {
	known, isKnown := test.(startingTruth)
	return isKnown && !known.startsTrue()
}

func (flag *FlagValue) startsTrue() bool { return flag.initial }

// Not is true while the flag is not set, for ShowsWhen and RendersWhen.
func (flag *FlagValue) Not() hyperscript.Expression {
	return condition{Value: hyperscript.Not(flag), starting: !flag.initial}
}

// IsEmpty is true while the list holds no item, for ShowsWhen and
// RendersWhen.
func (list *ListValue[Item]) IsEmpty() hyperscript.Expression {
	return condition{Value: list.Value().Property(hyperscript.PropertyLength).Equals(hyperscript.Number(0)), starting: len(list.items) == 0}
}
