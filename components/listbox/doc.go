// Package listbox renders a list of options shown inline, from which the
// user picks one or several: Chakra UI's Listbox and the WAI-ARIA listbox
// pattern.
//
// The list keeps focus and announces the highlighted option through
// aria-activedescendant. Arrow keys move the highlight (in a row or a grid
// when the list is horizontal or has columns), Enter and Space choose, and
// typing jumps to the next option whose label starts with what was typed.
// The selection is rendered on the server, and forms submit it through
// hidden inputs named after the listbox.
//
//	Listbox("language",
//		ListboxItem("go", "Go"),
//		ListboxItem("rust", "Rust"),
//		ListboxItemGroup("Scripting",
//			ListboxItem("python", "Python"),
//			ListboxItem("ruby", "Ruby").Disabled(),
//		),
//	).Label("Language").DefaultValue("go").VariantSolid()
//
// Its option engine, gomixListbox, is also what Select, Combobox and
// Command build on.
package listbox

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
