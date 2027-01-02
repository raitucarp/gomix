package element

// The values WAI-ARIA states are written with.
const (
	ariaTrue            = "true"
	ariaFalse           = "false"
	ariaMixed           = "mixed"
	ariaInvalidGrammar  = "grammar"
	ariaInvalidSpelling = "spelling"
)

// removeAria leaves a WAI-ARIA state out, which is its undefined value.
func (e *HtmlElement) removeAria(property ariaProperty) *HtmlElement {
	e.RemoveAttribute("aria-" + string(property))
	return e
}
