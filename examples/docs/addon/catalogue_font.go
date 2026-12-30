package addon

// CatalogueFont is one font of the google-fonts addon: its family as
// Google Fonts names it, the Go name of its style (which sets an element's
// font family) and the Go name of its loader (which installs it in an
// app), as an app's alias.go spells them; then the style itself, and the
// loader limited to the letters of the catalogue's sample word, which the
// catalogue shows in the family's own typeface.
type CatalogueFont struct {
	Family string
	Style  string
	Loader string
	Apply  ApplyProp
	Sample loadableFont
}
