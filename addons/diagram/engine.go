package diagram

// Engine is the Graphviz program that lays a DOT graph out.
type Engine string

// The layout engines; EngineDot unless set.
const (
	// EngineDot lays a graph out in ranks, for flows and hierarchies.
	EngineDot Engine = "dot"
	// EngineNeato lays a graph out like springs, for networks.
	EngineNeato Engine = "neato"
	// EngineForceDirected is neato for larger graphs.
	EngineForceDirected Engine = "fdp"
	// EngineScalableForceDirected is the force-directed layout for very
	// large graphs.
	EngineScalableForceDirected Engine = "sfdp"
	// EngineCircular lays a graph out in circles.
	EngineCircular Engine = "circo"
	// EngineRadial lays a graph out in rings round its first node.
	EngineRadial Engine = "twopi"
	// EngineOsage packs clusters of a graph into rectangles.
	EngineOsage Engine = "osage"
)
