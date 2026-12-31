// Package file_upload renders a file field with a drop zone and a list of
// the chosen files.
//
// The field is a native file input, so the files submit with the form
// (which needs enctype="multipart/form-data") and the field works without
// JavaScript. The behaviour script hides the native input behind the drop
// zone, accepts dropped files, checks them against the accepted types, the
// maximum count and the maximum size, lists them with a remove button, and
// keeps the native input's files in step.
//
//	FileUpload().Name("attachments").MaximumFiles(5).Accept("image/*", ".pdf")
//	FileUpload(
//		FileUploadLabel("Avatar"),
//		FileUploadTrigger(Text("Choose a picture")),
//		FileUploadItemGroup(),
//	).Name("avatar").Accept("image/*")
package file_upload

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -scope=element,styles,value,theme,components,components/ui,components/internal/behavior,components/internal/glyph,components/internal/messages -tidy=false
//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts
