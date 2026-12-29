package prose

// descendant styles the elements inside the prose that match selector.
func descendant(selector string, props ...ApplyProp) ApplyProp {
	return AllDescendants(Is(append([]ApplyProp{SelectorParam(selector)}, props...)...))
}
