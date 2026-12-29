package addon

// The names the Alpine examples refer to: data objects, stores, bind
// objects, and their state and methods, all defined in the files under
// alpine/. Go code names behaviour; it never writes it.
const (
	counterData      = "addonCounter"
	counterCount     = "count"
	counterIncrement = "increment"
	counterReset     = "reset"

	greetingData     = "addonGreeting"
	greetingName     = "name"
	greetingSentence = "greeting"

	fruitsData  = "addonFruits"
	fruitsList  = "fruits"
	fruitsAdd   = "add"
	fruitsFull  = "full"
	fruitName   = "fruit"
	fruitNumber = "index"

	disclosureData   = "addonDisclosure"
	disclosureOpen   = "open"
	disclosureToggle = "toggle"
	disclosureClose  = "close"

	maskedData = "addonMasked"
	maskedDate = "date"

	visibilityData    = "addonVisibility"
	visibilityVisible = "visible"
	visibilityShow    = "show"
	visibilityHide    = "hide"

	// anchorButton is the x-ref the anchored menu is placed against.
	anchorButton = "addonAnchorButton"

	toggleData     = "addonToggle"
	toggleBinding  = "addonPressable"
	togglePressed  = "pressed"
	cartButtonData = "addonCartButton"
	cartButtonAdd  = "add"
	cartBadgeData  = "addonCartBadge"
	cartBadgeItems = "items"
)
