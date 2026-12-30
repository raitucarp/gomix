package addon

// CatalogueFont is one font of the google-fonts addon: its family as
// Google Fonts names it, the Go name of its style (which sets an element's
// font family) and the Go name of its loader (which installs it in an
// app), as an app's alias.go spells them.
type CatalogueFont struct {
	Family string
	Style  string
	Loader string
}
