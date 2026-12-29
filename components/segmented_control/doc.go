// Package segmented_control renders a row of mutually exclusive options
// with a highlight that slides to the chosen one: Chakra UI's
// SegmentedControl.
//
// The options are native radio buttons in one group, so the control
// submits its value, follows the radio keyboard pattern (one Tab stop, the
// arrow keys move and choose) and works without JavaScript, the chosen
// option then shaded by CSS. The behaviour script only animates the
// highlight between options.
//
//	SegmentedControl(
//		SegmentedControlItem("list", Text("List")),
//		SegmentedControlItem("board", Text("Board")),
//	).Name("view").DefaultValue("list")
package segmented_control

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
