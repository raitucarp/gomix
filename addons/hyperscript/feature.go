package hyperscript

import "strings"

// Feature is a part of a script that stands on its own: a handler, a
// function, a watch or a declaration.
type Feature interface {
	// HyperscriptFeature is the hyperscript that declares it.
	HyperscriptFeature() string
}

// feature is a feature written as it reads.
type feature string

// HyperscriptFeature is the hyperscript that declares the feature.
func (written feature) HyperscriptFeature() string { return string(written) }

// features joins features, one to a line.
func features(list []Feature) string {
	written := make([]string, 0, len(list))
	for _, each := range list {
		if each == nil {
			continue
		}
		if text := each.HyperscriptFeature(); text != "" {
			written = append(written, text)
		}
	}
	return strings.Join(written, "\n")
}

// On runs commands each time handler's event happens.
func On(handler Handler, commands ...Command) *HandlerFeature {
	return &HandlerFeature{opening: "on " + handler.HyperscriptHandler(), commands: commands}
}

// HandlerFeature runs commands, catching what fails in them when Catch is
// given.
type HandlerFeature struct {
	opening  string
	commands []Command
	catch    []Command
	caught   Value
	finally  []Command
}

// Catch runs commands body gives when a command fails, given what it
// threw.
func (handler *HandlerFeature) Catch(body func(thrown Value) []Command) *HandlerFeature {
	handler.caught = plain(GeneratedName("Error"))
	handler.catch = body(handler.caught)
	return handler
}

// Finally runs commands at the end, whether or not one failed.
func (handler *HandlerFeature) Finally(commands ...Command) *HandlerFeature {
	handler.finally = commands
	return handler
}

// HyperscriptFeature is the hyperscript that declares the handler.
func (handler *HandlerFeature) HyperscriptFeature() string {
	written := handler.opening + " " + body(handler.commands)
	if handler.catch != nil {
		written += " catch " + handler.caught.source + " " + body(handler.catch)
	}
	if handler.finally != nil {
		written += " finally " + body(handler.finally)
	}
	return written + " end"
}

// Init runs commands once, when hyperscript starts the element.
func Init(commands ...Command) Feature {
	return feature("init " + body(commands) + " end")
}

// InitImmediately runs commands once, as soon as hyperscript reads the
// element, before the features after it are set up.
func InitImmediately(commands ...Command) Feature {
	return feature("init immediately " + body(commands) + " end")
}

// Live runs commands now and again whenever a value they read changes.
func Live(commands ...Command) Feature {
	return feature("live " + body(commands) + " end")
}

// When runs commands whenever watched changes, with It as its new value.
// Join several with Value.Or to watch them all.
func When(watched Expression, commands ...Command) Feature {
	return feature("when " + watched.HyperscriptExpression() + " changes " + body(commands) + " end")
}

// Bind keeps two places equal, both ways: a variable and a control, or two
// variables. A control's value, checked state or number is chosen for it.
// As they start, first takes second's value, when second has one.
func Bind(first Assignable, second Expression) Feature {
	return feature("bind " + first.HyperscriptExpression() + " to " + operand(second))
}

// BindControl keeps a form control and a place equal, both ways, as Bind
// does, but the control takes the place's value as they start, when the
// place has one: a value read as the page starts, such as one saved in the
// browser, is not replaced by what the control was written with.
func BindControl(control Expression, place Assignable) Feature {
	return feature("bind " + operand(control) + " to " + place.HyperscriptExpression())
}

// Declare gives an element variable its first value, as the element
// starts.
func Declare(variable Assignable, value Expression) Feature {
	return feature("set " + variable.HyperscriptExpression() + " to " + value.HyperscriptExpression())
}

// JavaScript runs source, JavaScript embedded from a file of its own, as
// the script starts. Functions it returns in an object can be called from
// the script by their names.
func JavaScript(source string) Feature {
	return feature("js " + strings.TrimSpace(source) + " end")
}
