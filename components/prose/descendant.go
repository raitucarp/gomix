package prose

import "github.com/raitucarp/gomix/styles"

// descendant styles the elements inside the prose that match selector.
func descendant(selector string, props ...styles.ApplyProp) styles.ApplyProp {
	return styles.AllDescendants(styles.Is(append([]styles.ApplyProp{styles.SelectorParam(selector)}, props...)...))
}
