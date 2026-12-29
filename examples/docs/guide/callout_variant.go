package guide

// CalloutVariant is the look of a callout.
type CalloutVariant string

const (
	// CalloutSubtle tints the callout with its palette.
	CalloutSubtle CalloutVariant = "subtle"
	// CalloutOutline draws the callout's border in its palette.
	CalloutOutline CalloutVariant = "outline"
	// CalloutSolid fills the callout with its palette's solid colour.
	CalloutSolid CalloutVariant = "solid"
)
