package validation

// TagName is the struct tag that names a field's rules, separated by
// commas, each either a word or a word, an equals sign and its value.
const TagName = "validate"

// Rule is a check a field's value must pass, as its tag names it.
type Rule string

const (
	// RuleRequired, "required", needs a value: text that is not only
	// spaces, a number other than zero, true, or at least one item.
	RuleRequired Rule = "required"
	// RuleMinimum, "minimum=18", needs a number at least the one given.
	RuleMinimum Rule = "minimum"
	// RuleMaximum, "maximum=99.5", needs a number at most the one given.
	RuleMaximum Rule = "maximum"
	// RuleMinimumLength, "minimum-length=3", needs text of at least so
	// many characters, or at least so many items.
	RuleMinimumLength Rule = "minimum-length"
	// RuleMaximumLength, "maximum-length=280", needs text of at most so
	// many characters, or at most so many items.
	RuleMaximumLength Rule = "maximum-length"
	// RuleEmail, "email", needs an email address, such as ada@example.com.
	RuleEmail Rule = "email"
	// RuleWebAddress, "web-address", needs an http or https address.
	RuleWebAddress Rule = "web-address"
	// RuleOneOf, "one-of=draft published", needs one of the values given,
	// separated by spaces.
	RuleOneOf Rule = "one-of"
	// RulePattern, "pattern=^[a-z0-9-]+$", needs text the regular
	// expression matches in full; it must come last in the tag, since the
	// expression may hold commas.
	RulePattern Rule = "pattern"
	// RuleSameAs, "same-as=Password", needs the same value as the field
	// of that Go name, such as a password typed twice.
	RuleSameAs Rule = "same-as"
	// RuleInvalid is a value that could not be read at all, such as
	// letters sent for a number.
	RuleInvalid Rule = "invalid"
	// RuleCustom is a failure a Validate method found, made with Fail.
	RuleCustom Rule = "custom"
)
