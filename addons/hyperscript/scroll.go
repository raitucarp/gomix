package hyperscript

import "strconv"

// ScrollEdge is the part of an element ScrollTo brings into view.
type ScrollEdge string

// The parts of an element, from top to bottom and left to right.
const (
	ScrollTop    ScrollEdge = "top"
	ScrollMiddle ScrollEdge = "middle"
	ScrollBottom ScrollEdge = "bottom"
	ScrollLeft   ScrollEdge = "left"
	ScrollCenter ScrollEdge = "center"
	ScrollRight  ScrollEdge = "right"
)

// ScrollDirection is the way ScrollBy moves.
type ScrollDirection string

// The ways a page can scroll.
const (
	ScrollUp        ScrollDirection = "up"
	ScrollDown      ScrollDirection = "down"
	ScrollLeftward  ScrollDirection = "left"
	ScrollRightward ScrollDirection = "right"
)

// ScrollTo scrolls target into view.
func ScrollTo(target Expression) *ScrollCommand {
	return &ScrollCommand{target: target}
}

// ScrollBy scrolls the page, or Of's element, by pixels in direction.
func ScrollBy(direction ScrollDirection, pixels int) *ScrollCommand {
	return &ScrollCommand{direction: direction, pixels: pixels}
}

// ScrollCommand scrolls.
type ScrollCommand struct {
	target    Expression
	edges     []ScrollEdge
	offset    int
	container Expression
	direction ScrollDirection
	pixels    int
	behaviour string
}

// At brings these parts of the element into view: a vertical one, a
// horizontal one, or both.
func (scroll *ScrollCommand) At(edges ...ScrollEdge) *ScrollCommand {
	scroll.edges = edges
	return scroll
}

// Offset stops pixels short of the element, or past it when negative.
func (scroll *ScrollCommand) Offset(pixels int) *ScrollCommand {
	scroll.offset = pixels
	return scroll
}

// In scrolls container rather than the page.
func (scroll *ScrollCommand) In(container Expression) *ScrollCommand {
	scroll.container = container
	return scroll
}

// Of scrolls target by the amount, rather than the page.
func (scroll *ScrollCommand) Of(target Expression) *ScrollCommand {
	scroll.target = target
	return scroll
}

// Smoothly glides to the place.
func (scroll *ScrollCommand) Smoothly() *ScrollCommand {
	scroll.behaviour = " smoothly"
	return scroll
}

// Instantly jumps to the place.
func (scroll *ScrollCommand) Instantly() *ScrollCommand {
	scroll.behaviour = " instantly"
	return scroll
}

// HyperscriptCommand is the hyperscript that scrolls.
func (scroll *ScrollCommand) HyperscriptCommand() string {
	if scroll.direction != "" {
		written := "scroll"
		if scroll.target != nil {
			written += " " + operand(scroll.target)
		}
		return written + " " + string(scroll.direction) + " by " + strconv.Itoa(scroll.pixels) + "px" + scroll.behaviour
	}
	written := "scroll to"
	if len(scroll.edges) > 0 {
		written += " the"
		for _, edge := range scroll.edges {
			written += " " + string(edge)
		}
		written += " of"
	}
	written += " " + operand(scroll.target)
	switch {
	case scroll.offset > 0:
		written += " + " + strconv.Itoa(scroll.offset) + "px"
	case scroll.offset < 0:
		written += " - " + strconv.Itoa(-scroll.offset) + "px"
	}
	if scroll.container != nil {
		written += " in " + operand(scroll.container)
	}
	return written + scroll.behaviour
}
