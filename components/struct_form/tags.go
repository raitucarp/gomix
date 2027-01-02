package struct_form

// The struct tags a field is described with.
const (
	tagName        = "form"
	tagLabel       = "label"
	tagHint        = "hint"
	tagPlaceholder = "placeholder"
	tagInput       = "input"
	tagOptions     = "options"
	tagRequired    = "required"
	tagMinLength   = "minlength"
	tagMaxLength   = "maxlength"
	tagMinimum     = "min"
	tagMaximum     = "max"
	tagPattern     = "pattern"
)

// skipped is the form tag of a field left out of the form.
const skipped = "-"

// optionSeparator separates the choices of the options tag.
const optionSeparator = ","
