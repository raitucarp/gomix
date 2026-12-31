// Package combobox renders a text input with a list of suggestions that
// narrows as the user types: Open UI's combobox and filterable select,
// and the WAI-ARIA combobox pattern with list autocomplete.
//
// Focus stays in the input; the arrow keys move a highlight through the
// visible options, announced with aria-activedescendant, Enter chooses
// and Escape closes the list or clears the input. The options are filtered
// in the browser, or, with Remote, fetched from the server by htmx as the
// user types. The chosen value is submitted through a hidden input named
// after the combobox; Creatable offers the typed text as a new value.
//
//	Combobox("country",
//		ComboboxItem("fr", "France"),
//		ComboboxItem("de", "Germany"),
//		ComboboxItem("id", "Indonesia"),
//	).Label("Country").Placeholder("Search countries").Empty("No country matches")
package combobox

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
