// Package editable renders text that turns into a field when the reader
// edits it: Chakra UI's Editable, for inline renaming.
//
// Enter (or leaving the field) saves the change and Escape discards it.
// The field is a real input or textarea, so the text submits with its form;
// without JavaScript the field simply stays visible.
//
//	Editable(EditablePreview(), EditableInput()).DefaultValue("Weekly report").Name("title")
//	Editable(
//		EditablePreview(), EditableInput(),
//		EditableControl(EditableEditTrigger(), EditableSubmitTrigger(), EditableCancelTrigger()),
//	).ActivationDoubleClick()
package editable

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
