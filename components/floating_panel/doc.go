// Package floating_panel renders a panel that floats over the page and
// that people can move, resize, minimize and maximize, such as a chat
// window or an inspector.
//
// The panel is a manual popover in the top layer, opened and closed by
// its trigger through popovertarget, so it stays open while people work
// on the page. Dragging its header moves it, the arrow keys move it while
// the header has focus, and its edges and corners resize it. Its stage
// triggers minimize it to its header, maximize it to fill the window and
// restore it.
//
//	FloatingPanel("notes",
//		FloatingPanelTrigger(Text("Notes")),
//		FloatingPanelContent(
//			FloatingPanelHeader(
//				FloatingPanelTitle(Text("Notes")),
//				FloatingPanelControl(
//					FloatingPanelStageTrigger(StageMinimized),
//					FloatingPanelStageTrigger(StageMaximized),
//					FloatingPanelStageTrigger(StageDefault),
//					FloatingPanelCloseTrigger(),
//				),
//			),
//			FloatingPanelBody(Text("Write here.")),
//		),
//	)
package floating_panel

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
