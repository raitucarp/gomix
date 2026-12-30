package grid

// AutoFlow is how a grid places children that are not given a track.
type AutoFlow string

const (
	// AutoFlowRow fills each row before starting the next, the default.
	AutoFlowRow AutoFlow = "row"
	// AutoFlowColumn fills each column before starting the next.
	AutoFlowColumn AutoFlow = "column"
	// AutoFlowDense fills rows, back-filling holes with later children.
	AutoFlowDense AutoFlow = "dense"
	// AutoFlowRowDense is AutoFlowDense spelled out.
	AutoFlowRowDense AutoFlow = "row-dense"
	// AutoFlowColumnDense fills columns, back-filling holes.
	AutoFlowColumnDense AutoFlow = "column-dense"
)
