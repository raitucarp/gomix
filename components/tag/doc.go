// Package tag renders a compact label for a category, a filter or a value
// someone picked: Open UI's Tag.
//
// A tag holds a label and, optionally, an element before and after it,
// such as an icon, an avatar or a close trigger. Pressing a close trigger
// dispatches a cancelable "tag-close" event from the tag; unless a
// listener cancels it, the tag hides itself and focus moves to the next
// tag's close trigger.
//
//	Tag(
//		TagStartElement(Icon(LuHash())),
//		TagLabel(Text("design")),
//		TagEndElement(TagCloseTrigger().Label("Remove design")),
//	).VariantSubtle().PaletteBlue()
package tag

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
