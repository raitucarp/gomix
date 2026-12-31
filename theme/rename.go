package theme

// Rename gives a theme a new name, so a theme built with Extend can carry
// a name of its own: theme.Extend(theme.Default, theme.Rename("harbour")).
func Rename(name string) ThemeParam {
	return func(t *Theme) {
		t.name = name
	}
}
