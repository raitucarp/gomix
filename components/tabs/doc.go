// Package tabs renders tabs: a list of tabs, each showing its own panel of
// content when selected. It is Chakra UI's Tabs and Open UI's tab set,
// following the WAI-ARIA tabs pattern.
//
// The selected tab is rendered on the server, so its panel shows before
// any script runs. In the browser the arrow keys, Home and End move
// between the tabs through the shared roving-focus behaviour; a tab is
// selected as soon as it is focused, or only when it is pressed with
// ManualActivation.
//
//	Tabs(
//		TabsList(
//			TabsTrigger("account", Text("Account")),
//			TabsTrigger("password", Text("Password")),
//		),
//		TabsContent("account", Text("Change your name and email.")),
//		TabsContent("password", Text("Choose a new password.")),
//	).DefaultValue("account").VariantEnclosed()
package tabs

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
