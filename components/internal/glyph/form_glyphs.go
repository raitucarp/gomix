package glyph

import lu "github.com/raitucarp/gomix/icons/lucide"

// The glyphs of the advanced form controls.
const (
	// Pipette is the eyedropper of a colour picker.
	Pipette Name = "pipette"
	// Document stands for a chosen file in a file upload's list.
	Document Name = "document"
	// Pencil starts editing an editable text.
	Pencil Name = "pencil"
	// CloudUpload marks a file upload's dropzone.
	CloudUpload Name = "cloud-upload"
)

func init() {
	defaults[Pipette] = lu.LuPipette
	defaults[Document] = lu.LuFile
	defaults[Pencil] = lu.LuPencil
	defaults[CloudUpload] = lu.LuCloudUpload
}
