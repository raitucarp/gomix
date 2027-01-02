package file_upload

import (
	"embed"

	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/i18n"
)

//go:embed scripts
var scripts embed.FS

func init() { behavior.RegisterScripts("file-upload", scripts) }

// fileUploadData is the data object of scripts/gomixFileUpload.js.
const fileUploadData behavior.ScriptData = "gomixFileUpload"

// Its bind objects, one per part.
const (
	inputBinding             behavior.ScriptBinding = "input"
	dropzoneBinding          behavior.ScriptBinding = "dropzone"
	itemGroupBinding         behavior.ScriptBinding = "itemGroup"
	itemDeleteTriggerBinding behavior.ScriptBinding = "itemDeleteTrigger"
	clearTriggerBinding      behavior.ScriptBinding = "clearTrigger"
)

// The messages gomixFileUpload says, with the templates they come from.
var fileUploadMessages = []struct {
	message  behavior.ScriptMessage
	template i18n.Template
}{
	{filesChosenMessage, messages.Messages.Templates().FilesChosen()},
	{allFilesRemovedMessage, messages.Messages.Templates().AllFilesRemoved()},
	{itemRemovedMessage, messages.Messages.Templates().ItemRemoved()},
	{removeItemMessage, messages.Messages.Templates().RemoveItem()},
	{fileRejectedMessage, messages.Messages.Templates().FileRejected()},
	{atMostFilesMessage, messages.Messages.Templates().AtMostFiles()},
	{typeNotAcceptedMessage, messages.Messages.Templates().TypeNotAccepted()},
	{largerThanMessage, messages.Messages.Templates().LargerThan()},
	{smallerThanMessage, messages.Messages.Templates().SmallerThan()},
	{alreadyChosenMessage, messages.Messages.Templates().AlreadyChosen()},
}

// The names of the messages, as the script says them.
const (
	filesChosenMessage     behavior.ScriptMessage = "files-chosen"
	allFilesRemovedMessage behavior.ScriptMessage = "all-files-removed"
	itemRemovedMessage     behavior.ScriptMessage = "item-removed"
	removeItemMessage      behavior.ScriptMessage = "remove-item"
	fileRejectedMessage    behavior.ScriptMessage = "file-rejected"
	atMostFilesMessage     behavior.ScriptMessage = "at-most-files"
	typeNotAcceptedMessage behavior.ScriptMessage = "type-not-accepted"
	largerThanMessage      behavior.ScriptMessage = "larger-than"
	smallerThanMessage     behavior.ScriptMessage = "smaller-than"
	alreadyChosenMessage   behavior.ScriptMessage = "already-chosen"
)

// options is the options object gomixFileUpload takes.
type options struct {
	Accept          []string `json:"accept,omitempty"`
	MaximumFiles    int      `json:"maxFiles"`
	MaximumFileSize int64    `json:"maxFileSize,omitempty"`
	MinimumFileSize int64    `json:"minFileSize,omitempty"`
	Progress        string   `json:"progress,omitempty"`
}
