package theme

// Variables returns a copy of the theme's variables, by namespace, for
// tools that read a theme, such as a design-token exporter. Changing the
// copy leaves the theme as it is.
func (t *Theme) Variables() Variables {
	return cloneVariables(t.variables)
}

// ConditionalVariables returns a copy of the variables the theme sets
// inside condition, such as DarkMode, by namespace.
func (t *Theme) ConditionalVariables(condition string) Variables {
	tokens, found := t.conditions[condition]
	if !found {
		return Variables{}
	}
	return cloneVariables(tokens.variables)
}
