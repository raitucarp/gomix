package hyperscript

// VisibilityStrategy is how Show and Hide show and hide an element.
type VisibilityStrategy string

// The ways to show and hide an element.
const (
	// VisibilityDisplay sets display to none, the default.
	VisibilityDisplay VisibilityStrategy = "display"
	// VisibilityVisibility sets visibility to hidden, keeping its space.
	VisibilityVisibility VisibilityStrategy = "visibility"
	// VisibilityOpacity sets opacity to 0, keeping its space.
	VisibilityOpacity VisibilityStrategy = "opacity"
	// VisibilityHidden sets the hidden attribute.
	VisibilityHidden VisibilityStrategy = "hidden"
	// VisibilityTailwindDisplay adds Tailwind's hidden class.
	VisibilityTailwindDisplay VisibilityStrategy = "twDisplay"
	// VisibilityTailwindVisibility adds Tailwind's invisible class.
	VisibilityTailwindVisibility VisibilityStrategy = "twVisibility"
	// VisibilityTailwindOpacity adds Tailwind's opacity-0 class.
	VisibilityTailwindOpacity VisibilityStrategy = "twOpacity"
)

// Show shows target.
func Show(target Expression) *VisibilityCommand {
	return &VisibilityCommand{verb: "show", target: target}
}

// Hide hides target.
func Hide(target Expression) *VisibilityCommand {
	return &VisibilityCommand{verb: "hide", target: target}
}

// VisibilityCommand shows or hides elements.
type VisibilityCommand struct {
	verb      string
	target    Expression
	strategy  VisibilityStrategy
	display   string
	condition Expression
}

// With shows or hides through strategy.
func (visibility *VisibilityCommand) With(strategy VisibilityStrategy) *VisibilityCommand {
	visibility.strategy = strategy
	return visibility
}

// Displaying shows the element with this display value, such as flex.
func (visibility *VisibilityCommand) Displaying(display Display) *VisibilityCommand {
	visibility.strategy = VisibilityDisplay
	visibility.display = string(display)
	return visibility
}

// When shows the elements for which condition is true and hides the
// others, or, for Hide, the other way round.
func (visibility *VisibilityCommand) When(condition Expression) *VisibilityCommand {
	visibility.condition = condition
	return visibility
}

// HyperscriptCommand is the hyperscript that shows or hides.
func (visibility *VisibilityCommand) HyperscriptCommand() string {
	written := visibility.verb + " " + operand(visibility.target)
	if visibility.strategy != "" {
		written += " with *" + string(visibility.strategy)
		if visibility.display != "" {
			written += ": " + visibility.display
		}
	}
	if visibility.condition != nil {
		written += " when " + visibility.condition.HyperscriptExpression()
	}
	return written
}

// Display is a value of the display style Show can give an element.
type Display string

// Display values.
const (
	DisplayBlock       Display = "block"
	DisplayContents    Display = "contents"
	DisplayFlex        Display = "flex"
	DisplayGrid        Display = "grid"
	DisplayInline      Display = "inline"
	DisplayInlineBlock Display = "inline-block"
	DisplayInlineFlex  Display = "inline-flex"
	DisplayInlineGrid  Display = "inline-grid"
)
