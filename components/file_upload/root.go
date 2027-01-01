package file_upload

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a file upload: the native file input and its parts.
type RootComponent struct {
	element *element.HtmlElement
	input   *element.HtmlElement
	labels  []*element.HtmlElement
	id      string
	options options
}

// Root renders a file upload of parts: a Label, a Dropzone, a Trigger, an
// ItemGroup and a ClearTrigger, in any order. Without parts it shows a
// Dropzone and an ItemGroup. It takes one file until MaximumFiles says
// otherwise.
func Root(parts ...components.IsComponent) *RootComponent {
	upload := &RootComponent{
		element: element.Div().Element(),
		input:   element.Input().Type(element.FileInputType).Element(),
		options: options{MaximumFiles: 1},
	}
	recipe.Part(upload.element, ui.RootPart)
	recipe.Part(upload.input, partInput)
	inputBinding.Bind(upload.input)
	upload.element.Children(upload.input)

	if len(parts) == 0 {
		parts = []components.IsComponent{Dropzone(), ItemGroup()}
	}
	for _, part := range parts {
		switch part := part.(type) {
		case *LabelComponent:
			upload.labels = append(upload.labels, part.element)
		case *DropzoneComponent:
			upload.labels = append(upload.labels, part.element)
		case *TriggerComponent:
			upload.labels = append(upload.labels, part.element)
		}
		upload.element.Children(part.Element())
	}

	region := element.Span().Element()
	recipe.Part(region, partLiveRegion)
	region.AddAttribute("aria-live", "polite")
	region.Role("status")
	upload.element.Children(region)

	upload.setId(fieldId(""))
	upload.attach()
	return upload
}

// fieldId derives the input's id from its name, so labels can point at it.
func fieldId(name string) string {
	hash := fnv.New32a()
	hash.Write([]byte(name))
	return "gomix-file-upload-" + strconv.FormatUint(uint64(hash.Sum32()), 36)
}

// setId sets the input's id and points every label at it.
func (upload *RootComponent) setId(id string) {
	upload.id = id
	upload.input.AddAttribute("id", id)
	for _, label := range upload.labels {
		label.AddAttribute("for", id)
	}
}

// attach (re)creates the behaviour with the current options.
func (upload *RootComponent) attach() {
	fileUploadData.Attach(upload.element, upload.options)
	for _, said := range fileUploadMessages {
		said.message.Attach(upload.element, said.template)
	}
}

// Name names the files in the submitted form. Unless Id says otherwise,
// the input's id derives from it.
func (upload *RootComponent) Name(name string) *RootComponent {
	upload.input.AddAttribute("name", name)
	if strings.HasPrefix(upload.id, "gomix-file-upload-") {
		upload.setId(fieldId(name))
	}
	return upload
}

// Id sets the input's id, for a label elsewhere on the page.
func (upload *RootComponent) Id(id element.ElementIdentifier) *RootComponent {
	upload.setId(string(string(id)))
	return upload
}

// Accept limits the files to types: extensions such as ".pdf", types such
// as "image/png", or families such as "image/*".
func (upload *RootComponent) Accept(types ...string) *RootComponent {
	upload.options.Accept = types
	upload.input.AddAttribute("accept", strings.Join(types, ","))
	upload.attach()
	return upload
}

// MaximumFiles sets how many files the field takes; 0 takes any number.
// More than one lets the picker choose several and adds new files to the
// list instead of replacing it.
func (upload *RootComponent) MaximumFiles(count int) *RootComponent {
	upload.options.MaximumFiles = count
	if count == 1 {
		upload.input.RemoveAttribute("multiple")
	} else {
		upload.input.AddAttributeBool("multiple")
	}
	upload.attach()
	return upload
}

// MaximumFileSize rejects files larger than bytes.
func (upload *RootComponent) MaximumFileSize(bytes int64) *RootComponent {
	upload.options.MaximumFileSize = bytes
	upload.attach()
	return upload
}

// MinimumFileSize rejects files smaller than bytes.
func (upload *RootComponent) MinimumFileSize(bytes int64) *RootComponent {
	upload.options.MinimumFileSize = bytes
	upload.attach()
	return upload
}

// Capture asks a phone to take the file with a camera.
func (upload *RootComponent) Capture(capture Capture) *RootComponent {
	upload.input.AddAttribute("capture", string(capture))
	return upload
}

// Label names the input for assistive technology when no Label part
// does, e.g. "Attachments".
func (upload *RootComponent) Label(label string) *RootComponent {
	upload.input.Aria("label", label)
	return upload
}

// Required requires a file before the form submits.
func (upload *RootComponent) Required() *RootComponent {
	upload.input.AddAttributeBool("required")
	return upload
}

// Disabled keeps files from being chosen.
func (upload *RootComponent) Disabled() *RootComponent {
	upload.input.AddAttributeBool("disabled")
	upload.element.AddAttributeBool("data-disabled")
	return upload
}

// Invalid marks the field as failing validation.
func (upload *RootComponent) Invalid() *RootComponent {
	upload.input.Aria("invalid", "true")
	upload.element.AddAttributeBool("data-invalid")
	return upload
}

// Palette sets the colour of the drop area while files are dragged over
// it, and of the focus ring.
func (upload *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(upload.element, palette)
	return upload
}

// Element returns the file upload's element.
func (upload *RootComponent) Element() *element.HtmlElement { return upload.element }

// Component returns the file upload for utility styles.
func (upload *RootComponent) Component() *components.Comp {
	return &components.Comp{El: upload.element}
}
