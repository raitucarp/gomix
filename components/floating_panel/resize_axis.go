package floating_panel

// resizeAxis is the edge or corner a resize trigger drags.
type resizeAxis string

// The resize triggers every resizable panel has, one per edge and corner.
var resizeAxes = []resizeAxis{
	"top", "bottom", "start", "end",
	"top-start", "top-end", "bottom-start", "bottom-end",
}
