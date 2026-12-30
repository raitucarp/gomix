package diagram

// Direction is the way a flowchart flows.
type Direction string

// The ways a flowchart can flow; top to bottom unless set.
const (
	DirectionTopToBottom Direction = "TB"
	DirectionBottomToTop Direction = "BT"
	DirectionLeftToRight Direction = "LR"
	DirectionRightToLeft Direction = "RL"
)
