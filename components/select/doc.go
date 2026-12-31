//gomix:alias Select

// Package selectbox renders a field for picking one value, or several,
// from a list: Open UI's customizable select. The package is named
// selectbox because select is a Go keyword; its parts are aliased as
// Select, SelectItem and SelectItemGroup.
//
// A native select element always holds the value, so the field submits
// with forms and works before any script runs. Where the browser supports
// appearance: base-select, that select is styled and used as it is. Where
// it does not, and whenever several values can be chosen or options carry
// icons or descriptions, a button and a popover listbox drawn from the same
// items take its place and keep the native select in sync.
//
//	Select("framework",
//		SelectItem("react", "React"),
//		SelectItem("vue", "Vue"),
//		SelectItemGroup("Server",
//			SelectItem("go", "Go templates"),
//			SelectItem("rails", "Rails").Disabled(),
//		),
//	).Label("Framework").Placeholder("Choose a framework").Clearable()
package selectbox

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
