package ui

import "github.com/raitucarp/gomix/components/internal/behavior"

// Orientation is the axis a component is laid out on, rendered as
// data-orientation.
type Orientation = behavior.Orientation

const (
	OrientationHorizontal = behavior.Horizontal
	OrientationVertical   = behavior.Vertical
)

// Placement is where a floating part sits relative to its anchor, rendered
// as data-placement.
type Placement = behavior.Placement

const (
	PlacementTop         = behavior.Top
	PlacementTopStart    = behavior.TopStart
	PlacementTopEnd      = behavior.TopEnd
	PlacementBottom      = behavior.Bottom
	PlacementBottomStart = behavior.BottomStart
	PlacementBottomEnd   = behavior.BottomEnd
	PlacementLeft        = behavior.Left
	PlacementLeftStart   = behavior.LeftStart
	PlacementLeftEnd     = behavior.LeftEnd
	PlacementRight       = behavior.Right
	PlacementRightStart  = behavior.RightStart
	PlacementRightEnd    = behavior.RightEnd
)
