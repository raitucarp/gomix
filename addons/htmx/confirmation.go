package htmx

// Confirm asks the user to confirm before sending the request: hx-confirm.
func (builder *htmx) Confirm(question string) *htmx {
	return builder.attribute("hx-confirm", question)
}

// Prompt asks the user for a value and sends it in the HX-Prompt header:
// hx-prompt. It needs ExtensionPrompt, which ExtensionAddon loads.
func (builder *htmx) Prompt(question string) *htmx {
	return builder.attribute("hx-prompt", question)
}

// Validate checks the element's form fields before sending the request,
// as a form submission would: hx-validate.
func (builder *htmx) Validate() *htmx { return builder.attribute("hx-validate", "true") }
