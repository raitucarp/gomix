package component

func init() {
	Register(ComponentPage{
		Name:        "FileUpload",
		Summary:     "A file field with a drop zone and a list of the chosen files.",
		AlsoKnownAs: []string{"Dropzone", "File input", "File picker"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicFileUpload),
			Demonstrate("Several files", multipleFileUpload),
			Demonstrate("Button only", buttonFileUpload),
			Demonstrate("Custom drop zone", customDropzoneFileUpload),
			Demonstrate("Camera", cameraFileUpload),
			Demonstrate("Disabled", disabledFileUpload),
		},
		Parts: []AnatomyPart{
			Anatomy("FileUpload", "div", "Holds the native file input and the parts."),
			Anatomy("Input", "input", "The native file input: it submits the files and is the picker without JavaScript."),
			Anatomy("FileUploadLabel", "label", "The field's visible name."),
			Anatomy("FileUploadDropzone", "label", "Takes dropped files, and opens the picker when clicked."),
			Anatomy("FileUploadTrigger", "label", "A button that opens the picker."),
			Anatomy("FileUploadItemGroup", "ul", "Lists the chosen files with a preview, their name, size and a remove button."),
			Anatomy("FileUploadClearTrigger", "button", "Removes every chosen file."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Tab", "Moves focus to the file input, which lights up the drop zone."),
			Keystroke("Enter, Space", "Opens the file picker."),
		},
		Accessibility: []string{
			"The native file input stays in the page, visually hidden behind the drop zone, so keyboard and assistive technology use it directly.",
			"Every change, picked, dropped or removed, is written back to the native input, so the form submits exactly the listed files.",
			"Rejected files (wrong type, too many, too large) are announced in a live region with the reason.",
			"Remember enctype=\"multipart/form-data\" on the form.",
		},
	})
}

func basicFileUpload() IsComponent {
	return FileUpload().Name("attachment").Label("Attachment")
}

func multipleFileUpload() IsComponent {
	return FileUpload(
		FileUploadLabel("Photos"),
		FileUploadDropzone(),
		FileUploadItemGroup(),
		FileUploadClearTrigger(),
	).Name("photos").Accept("image/*").MaximumFiles(5).MaximumFileSize(5_000_000)
}

func buttonFileUpload() IsComponent {
	return FileUpload(
		FileUploadTrigger(Text("Upload a résumé")),
		FileUploadItemGroup(),
	).Name("resume").Accept(".pdf", ".doc", ".docx")
}

func customDropzoneFileUpload() IsComponent {
	return FileUpload(
		FileUploadDropzone(
			FileUploadDropzoneText("Drop your invoices here"),
			FileUploadDropzoneHint("PDF only, up to 10 files of 2 MB each"),
		),
		FileUploadItemGroup(),
	).Name("invoices").Accept("application/pdf").MaximumFiles(10).MaximumFileSize(2_000_000).PalettePurple()
}

func cameraFileUpload() IsComponent {
	return FileUpload(FileUploadTrigger(Text("Take a photo")), FileUploadItemGroup()).
		Name("receipt").
		Accept("image/*").
		CaptureEnvironment()
}

func disabledFileUpload() IsComponent {
	return FileUpload().Name("attachment").Label("Attachment").Disabled()
}
