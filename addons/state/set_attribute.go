package state

// SetAttribute sets target's attribute to what value reads, such as
// AriaExpanded to whether a panel is open.
func SetAttribute(target Target, attribute Attribute, value Expression) Change {
	return Change{command: "set @" + string(attribute) + " of " + target.reference + " to " + value.expression()}
}
