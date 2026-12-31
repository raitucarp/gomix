package hyperscript

import "strings"

// Add adds what is given to the element the script belongs to: classes,
// an attribute with Attribute(...).Equal, or styles with Styles. To adds
// them to another element.
func Add(what ...Expression) *AddCommand { return &AddCommand{what: what} }

// AddCommand adds classes, an attribute or styles.
type AddCommand struct {
	what      []Expression
	target    Expression
	condition Expression
}

// To adds to target instead.
func (add *AddCommand) To(target Expression) *AddCommand {
	add.target = target
	return add
}

// When adds only to the elements for which condition is true.
func (add *AddCommand) When(condition Expression) *AddCommand {
	add.condition = condition
	return add
}

// HyperscriptCommand is the hyperscript that adds.
func (add *AddCommand) HyperscriptCommand() string {
	written := "add " + spaced(add.what)
	if add.target != nil {
		written += " to " + operand(add.target)
	}
	if add.condition != nil {
		written += " when " + add.condition.HyperscriptExpression()
	}
	return written
}

// spaced writes expressions separated by spaces, as several classes are.
func spaced(expressions []Expression) string {
	written := make([]string, len(expressions))
	for index, expression := range expressions {
		written[index] = operand(expression)
	}
	return strings.Join(written, " ")
}

// StyleSetting is a style and its value, for Styles.
type StyleSetting struct {
	property StyleProperty
	value    Expression
}

// Styled pairs a style with its value.
func Styled(property StyleProperty, value Expression) StyleSetting {
	return StyleSetting{property: property, value: value}
}

// Styles are styles for Add to set on elements.
func Styles(settings ...StyleSetting) Value {
	written := make([]string, len(settings))
	for index, setting := range settings {
		written[index] = string(setting.property) + ": ${" + setting.value.HyperscriptExpression() + "}"
	}
	return plain("{" + strings.Join(written, "; ") + "}")
}

// StyleNames are styles for Remove to take off elements.
func StyleNames(properties ...StyleProperty) Value {
	written := make([]string, len(properties))
	for index, property := range properties {
		written[index] = string(property)
	}
	return plain("{" + strings.Join(written, "; ") + "}")
}
