package dialog

// ActionVariant is the look of an action trigger.
type ActionVariant string

const (
	// VariantOutline is a quiet, outlined button, for actions such as
	// Cancel.
	VariantOutline ActionVariant = "outline"
	// VariantSolid is a filled button in the dialog's palette, for the
	// action the dialog asks for.
	VariantSolid ActionVariant = "solid"
)
