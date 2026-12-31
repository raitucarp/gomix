package behavior

import (
	"encoding/json"
	"strings"
)

// dataName names an Alpine data object, defined in scripts/data/<name>.js.
type dataName string

// magicName names an Alpine magic, defined in scripts/magic/<name>.js.
type magicName string

// bindingName names a bind object of a data object, applied with x-bind.
type bindingName string

// Expr is an Alpine expression over component state, such as "open".
type Expr string

const (
	rovingFocusData dataName = "gomixRovingFocus"
	collectionData  dataName = "gomixCollection"

	anchorMagic magicName = "gomixAnchor"
	stateMagic  magicName = "gomixState"
	sayMagic    magicName = "gomixSay"

	// groupBinding is gomixRovingFocus's binding for the group element.
	groupBinding bindingName = "group"
	// itemBinding is gomixCollection's binding for a selectable item.
	itemBinding bindingName = "item"
)

// dataNames and magicNames list every behaviour, for checking that each
// has its script.
var (
	dataNames  = []dataName{rovingFocusData, collectionData}
	magicNames = []magicName{anchorMagic, stateMagic, sayMagic}
)

// with is the x-data value that creates the data object with options.
func (d dataName) with(options any) string {
	return string(d) + "(" + literal(options) + ")"
}

// call is the expression that calls the magic with args. An Expr argument
// is passed as written; any other value as a literal.
func (m magicName) call(args ...any) string {
	list := make([]string, len(args))
	for i, arg := range args {
		if e, ok := arg.(Expr); ok {
			list[i] = string(e)
		} else {
			list[i] = literal(arg)
		}
	}
	return "$" + string(m) + "(" + strings.Join(list, ", ") + ")"
}

// literal renders v as a JavaScript literal.
func literal(v any) string {
	out, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(out)
}
