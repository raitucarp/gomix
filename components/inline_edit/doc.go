// Package inline_edit renders text that turns into a field when the reader
// edits it, for inline renaming.
//
// Enter (or leaving the field) saves the change and Escape discards it.
// The field is a real input or textarea, so the text submits with its form;
// without JavaScript the field simply stays visible.
//
//	InlineEdit(InlineEditPreview(), InlineEditInput()).DefaultValue("Weekly report").Name("title")
//	InlineEdit(
//		InlineEditPreview(), InlineEditInput(),
//		InlineEditControl(InlineEditEditTrigger(), InlineEditSubmitTrigger(), InlineEditCancelTrigger()),
//	).ActivationDoubleClick()
package inline_edit

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
