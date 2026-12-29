package behavior

import "embed"

// overlayScripts are the behaviours overlays share: the invoker command
// fallback, modal dialogs and interest (hover and focus) popovers. They
// live outside scripts/ so that each keeps its own typed name here.
//
//go:embed overlay
var overlayScripts embed.FS

func init() {
	RegisterScripts("overlay", overlayScripts)
}

const (
	modalData    dataName = "gomixModal"
	interestData dataName = "gomixInterest"
)

// overlayDataNames list the overlay behaviours, for checking that each has
// its script.
var overlayDataNames = []dataName{modalData, interestData}
