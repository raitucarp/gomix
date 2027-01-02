package file_upload

import (
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/element"
)

const (
	// ProgressField is the form field the upload names itself in, before
	// its files, so the server can report on it: gomix.UploadProgressField.
	ProgressField = "gomix-upload-progress"
	// ProgressAddress is where the upload follows its progress, as an
	// event stream: gomix.UploadProgressPath.
	ProgressAddress = "/gomix/upload-progress"
)

// Progress shows how far the upload has come while its form submits: the
// script names the upload in a hidden field ahead of the files, follows
// the server's report at ProgressAddress, and fills a progress bar. The
// app reports with gomix.UploadProgress and gomix.ReceiveUploads; without
// the script the form submits as ever, with no bar.
//
//	FileUpload().Name("photos").MaximumFiles(20).Progress()
func (upload *RootComponent) Progress() *RootComponent {
	if upload.options.Progress != "" {
		return upload
	}
	name := element.Input().TypeHidden().Element()
	name.AddAttribute("name", ProgressField)
	recipe.Part(name, partProgressName)
	upload.element.GetNode().InsertBefore(name.GetNode(), upload.input.GetNode())

	bar := element.Progress().Max(1).Value(0).Element()
	recipe.Part(bar, partProgress)
	bar.AriaLabelTranslation(messages.Messages.Loading())
	bar.AddAttributeBool("hidden")
	upload.element.Children(bar)

	upload.options.Progress = ProgressAddress
	upload.attach()
	return upload
}
