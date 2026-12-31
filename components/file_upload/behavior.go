package file_upload

import (
	"embed"

	"github.com/raitucarp/gomix/i18n"
)

//go:embed scripts
var scripts embed.FS

func init() { RegisterScripts("file-upload", scripts) }

// fileUploadData is the data object of scripts/gomixFileUpload.js.
const fileUploadData ScriptData = "gomixFileUpload"

// Its bind objects, one per part.
const (
	inputBinding             ScriptBinding = "input"
	dropzoneBinding          ScriptBinding = "dropzone"
	itemGroupBinding         ScriptBinding = "itemGroup"
	itemDeleteTriggerBinding ScriptBinding = "itemDeleteTrigger"
	clearTriggerBinding      ScriptBinding = "clearTrigger"
)

// The messages gomixFileUpload says, with the templates they come from.
var fileUploadMessages = []struct {
	message  ScriptMessage
	template i18n.Template
}{
	{filesChosenMessage, Messages.Templates().FilesChosen()},
	{allFilesRemovedMessage, Messages.Templates().AllFilesRemoved()},
	{itemRemovedMessage, Messages.Templates().ItemRemoved()},
	{removeItemMessage, Messages.Templates().RemoveItem()},
	{fileRejectedMessage, Messages.Templates().FileRejected()},
	{atMostFilesMessage, Messages.Templates().AtMostFiles()},
	{typeNotAcceptedMessage, Messages.Templates().TypeNotAccepted()},
	{largerThanMessage, Messages.Templates().LargerThan()},
	{smallerThanMessage, Messages.Templates().SmallerThan()},
	{alreadyChosenMessage, Messages.Templates().AlreadyChosen()},
}

// The names of the messages, as the script says them.
const (
	filesChosenMessage     ScriptMessage = "files-chosen"
	allFilesRemovedMessage ScriptMessage = "all-files-removed"
	itemRemovedMessage     ScriptMessage = "item-removed"
	removeItemMessage      ScriptMessage = "remove-item"
	fileRejectedMessage    ScriptMessage = "file-rejected"
	atMostFilesMessage     ScriptMessage = "at-most-files"
	typeNotAcceptedMessage ScriptMessage = "type-not-accepted"
	largerThanMessage      ScriptMessage = "larger-than"
	smallerThanMessage     ScriptMessage = "smaller-than"
	alreadyChosenMessage   ScriptMessage = "already-chosen"
)

// options is the options object gomixFileUpload takes.
type options struct {
	Accept          []string `json:"accept,omitempty"`
	MaximumFiles    int      `json:"maxFiles"`
	MaximumFileSize int64    `json:"maxFileSize,omitempty"`
	MinimumFileSize int64    `json:"minFileSize,omitempty"`
}
