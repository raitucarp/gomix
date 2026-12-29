// Package splitter renders Splitter: panels side by side (or stacked)
// with a resize trigger between each pair that the user drags, or focuses
// and moves with the arrow keys, following the WAI-ARIA window splitter
// pattern.
//
// Panels are laid out by CSS from their sizes, so the page renders
// correctly before any script runs; the gomixSplitter behaviour only
// handles resizing.
//
//	Splitter(
//		SplitterPanel("files", Text("Files")).DefaultSize(30).MinSize(20),
//		SplitterResizeTrigger().Label("Resize files"),
//		SplitterPanel("editor", Text("Editor")),
//	).Element().Style(H(80))
package splitter

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,addons/alpinejs -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
