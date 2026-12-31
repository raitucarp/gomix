package i18n

import "strconv"

// Argument is a value given to a placeholder. The methods the gomix
// messages command writes make them; an app rarely needs to.
type Argument struct {
	name    string
	text    string
	number  int
	isWhole bool
}

// Text gives text to the placeholder {name}.
func Text(name, value string) Argument { return Argument{name: name, text: value} }

// Number gives a whole number to the placeholder {name:number}.
func Number(name string, value int) Argument {
	return Argument{name: name, number: value, isWhole: true}
}

// String is the argument as the message writes it.
func (argument Argument) String() string {
	if argument.isWhole {
		return strconv.Itoa(argument.number)
	}
	return argument.text
}
