package pricing

// The parts of a pricing section, each a class and data-part on its
// element. stylesheet.css names price, option and the period attribute
// with the same words.
const (
	partSwitch      = "switch"
	partSwitchLabel = "switch-label"
	partOption      = "option"
	partOptionInput = "option-input"
	partPlans       = "plans"
	partPlan        = "plan"
	partPlanHeader  = "plan-header"
	partPlanName    = "plan-name"
	partBadge       = "badge"
	partDescription = "description"
	partPrice       = "price"
	partAmount      = "amount"
	partUnit        = "unit"
	partFeatures    = "features"
	partFeature     = "feature"
	partCheck       = "check"
	partAction      = "action"
)

// periodAttribute marks a price with the period it is for.
const periodAttribute = "data-period"

// highlightedAttribute marks the highlighted plan.
const highlightedAttribute = "data-highlighted"
