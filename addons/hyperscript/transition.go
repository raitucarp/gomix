package hyperscript

import "time"

// Transition changes styles of the element the script belongs to, or Of's
// target, smoothly over time, then carries on.
func Transition(steps ...TransitionStep) *TransitionCommand {
	return &TransitionCommand{steps: steps}
}

// TransitionStep is one style a transition changes.
type TransitionStep struct {
	property StyleProperty
	from     Expression
	to       Expression
}

// Towards changes property to value.
func Towards(property StyleProperty, value Expression) TransitionStep {
	return TransitionStep{property: property, to: value}
}

// From starts the change at value.
func (step TransitionStep) From(value Expression) TransitionStep {
	step.from = value
	return step
}

// TransitionCommand changes styles over time.
type TransitionCommand struct {
	steps    []TransitionStep
	target   Expression
	duration time.Duration
	using    Expression
}

// Of changes the styles of target instead.
func (transition *TransitionCommand) Of(target Expression) *TransitionCommand {
	transition.target = target
	return transition
}

// Over takes duration.
func (transition *TransitionCommand) Over(duration time.Duration) *TransitionCommand {
	transition.duration = duration
	return transition
}

// Using changes with timing, a CSS transition such as "all 1s ease-in".
func (transition *TransitionCommand) Using(timing Expression) *TransitionCommand {
	transition.using = timing
	return transition
}

// HyperscriptCommand is the hyperscript that transitions.
func (transition *TransitionCommand) HyperscriptCommand() string {
	written := "transition"
	if transition.target != nil {
		owner := operand(transition.target) + "'s"
		if owner == "me's" {
			owner = "my"
		}
		written += " " + owner
	}
	for _, step := range transition.steps {
		written += " *" + string(step.property)
		if step.from != nil {
			written += " from " + operand(step.from)
		}
		written += " to " + operand(step.to)
	}
	switch {
	case transition.using != nil:
		written += " using " + operand(transition.using)
	case transition.duration > 0:
		written += " over " + Duration(transition.duration).source
	}
	return written
}

// ViewTransitionType is a kind of view transition, which a stylesheet
// styles through :active-view-transition-type with its Name.
type ViewTransitionType string

// NewViewTransitionType declares a kind of view transition of its own.
func NewViewTransitionType() ViewTransitionType {
	return ViewTransitionType(GeneratedName("Transition"))
}

// Name is the type as a stylesheet writes it.
func (kind ViewTransitionType) Name() string { return string(kind) }

// StartViewTransition runs commands as one view transition: the browser
// animates from the page before them to the page after.
func StartViewTransition(commands ...Command) *ViewTransitionCommand {
	return &ViewTransitionCommand{commands: commands}
}

// ViewTransitionCommand runs commands as a view transition.
type ViewTransitionCommand struct {
	commands []Command
	kind     ViewTransitionType
}

// Using marks the transition with kind.
func (transition *ViewTransitionCommand) Using(kind ViewTransitionType) *ViewTransitionCommand {
	transition.kind = kind
	return transition
}

// HyperscriptCommand is the hyperscript that runs the view transition.
func (transition *ViewTransitionCommand) HyperscriptCommand() string {
	written := "start a view transition"
	if transition.kind != "" {
		written += " using " + quote(string(transition.kind))
	}
	return written + " " + body(transition.commands) + " end"
}
