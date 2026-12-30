package hyperscript

import "regexp"

// PickFirst keeps the first count items of collection as It.
func PickFirst(count Expression, collection Expression) Command {
	return command("pick first " + operand(count) + " of " + operand(collection))
}

// PickLast keeps the last count items of collection as It.
func PickLast(count Expression, collection Expression) Command {
	return command("pick last " + operand(count) + " of " + operand(collection))
}

// PickRandom keeps one item of collection, picked at random, as It.
func PickRandom(collection Expression) Command {
	return command("pick random of " + operand(collection))
}

// PickRandomCount keeps count items of collection, picked at random, as
// It.
func PickRandomCount(count Expression, collection Expression) Command {
	return command("pick random " + operand(count) + " of " + operand(collection))
}

// PickItem keeps the item of collection at index, from zero, as It.
func PickItem(index Expression, collection Expression) Command {
	return command("pick item " + operand(index) + " of " + operand(collection))
}

// PickItems keeps the items of collection from start up to end as It.
// Inclusive and Exclusive say whether end is kept.
func PickItems(start Expression, end Expression, collection Expression) *RangeCommand {
	return &RangeCommand{kind: "items", start: start, end: end, collection: collection}
}

// PickCharacters keeps the characters of text from start up to end as It.
func PickCharacters(start Expression, end Expression, text Expression) *RangeCommand {
	return &RangeCommand{kind: "characters", start: start, end: end, collection: text}
}

// RangeStart is the start of a collection, for PickItems and
// PickCharacters.
func RangeStart() Value { return plain("start") }

// RangeEnd is the end of a collection, for PickItems and PickCharacters.
func RangeEnd() Value { return plain("end") }

// RangeCommand picks a run of items or characters.
type RangeCommand struct {
	kind       string
	start      Expression
	end        Expression
	collection Expression
	bound      string
}

// Inclusive keeps the item at end too.
func (pick *RangeCommand) Inclusive() *RangeCommand {
	pick.bound = " inclusive"
	return pick
}

// Exclusive leaves out the item at start as well as at end.
func (pick *RangeCommand) Exclusive() *RangeCommand {
	pick.bound = " exclusive"
	return pick
}

// HyperscriptCommand is the hyperscript that picks.
func (pick *RangeCommand) HyperscriptCommand() string {
	return "pick " + pick.kind + " " + operand(pick.start) + " to " + operand(pick.end) + pick.bound + " of " + operand(pick.collection)
}

// PickMatch keeps the first match of pattern in text as It: the whole
// match, then its groups.
func PickMatch(pattern *regexp.Regexp, text Expression) Command {
	return command("pick match of " + quote(pattern.String()) + " of " + operand(text))
}

// PickMatches keeps every match of pattern in text as It.
func PickMatches(pattern *regexp.Regexp, text Expression) Command {
	return command("pick matches of " + quote(pattern.String()) + " of " + operand(text))
}
