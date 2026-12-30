package hyperscript

// Make makes a new object of class, such as URL or Date, and keeps it as
// It, or in Called's place.
func Make(class Expression) *MakeCommand {
	return &MakeCommand{what: operand(class)}
}

// MakeElement makes a new element that selector describes: its tag, and
// its classes and id when given.
func MakeElement(selector Selector) *MakeCommand {
	return &MakeCommand{what: selector.query()}
}

// MakeCommand makes a new object or element.
type MakeCommand struct {
	what      string
	arguments []Expression
	called    Expression
}

// From makes it from arguments.
func (making *MakeCommand) From(arguments ...Expression) *MakeCommand {
	making.arguments = arguments
	return making
}

// Called keeps it in local as well as It.
func (making *MakeCommand) Called(local Place) *MakeCommand {
	making.called = local
	return making
}

// HyperscriptCommand is the hyperscript that makes.
func (making *MakeCommand) HyperscriptCommand() string {
	written := "make a " + making.what
	if len(making.arguments) > 0 {
		written += " from " + list(making.arguments)
	}
	if making.called != nil {
		written += " called " + making.called.HyperscriptExpression()
	}
	return written
}

// Classes of the browser Make can make.
var (
	ClassDate            = plain("Date")
	ClassUrl             = plain("URL")
	ClassMap             = plain("Map")
	ClassSet             = plain("Set")
	ClassFormData        = plain("FormData")
	ClassUrlSearchParams = plain("URLSearchParams")
	ClassAbortController = plain("AbortController")
)
