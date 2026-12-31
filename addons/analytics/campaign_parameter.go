package analytics

// Parameter is the name of a campaign parameter in an address.
type Parameter string

// The campaign parameters, in the order Link writes them.
const (
	ParameterSource          Parameter = "utm_source"
	ParameterMedium          Parameter = "utm_medium"
	ParameterName            Parameter = "utm_campaign"
	ParameterTerm            Parameter = "utm_term"
	ParameterContent         Parameter = "utm_content"
	ParameterIdentifier      Parameter = "utm_id"
	ParameterSourcePlatform  Parameter = "utm_source_platform"
	ParameterCreativeFormat  Parameter = "utm_creative_format"
	ParameterMarketingTactic Parameter = "utm_marketing_tactic"
)
