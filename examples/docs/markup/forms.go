package markup

func init() {
	Register(DocumentationPage{
		Section: Elements,
		Order:   5,
		Slug:    "forms",
		Title:   "Forms",
		Summary: "Inputs, labels, choices and ranges, with typed attributes for every control.",
		Content: formsPage,
	})
}

func formsPage() IsComponent {
	return Content(
		Headline("Forms"),
		Lead("Forms collect what a reader types and chooses. Their controls have the most attributes of any element, which is where typed methods help most."),
		Paragraph("Form controls are the most attribute-rich elements, and their attributes are where the types help most: an input's Type is an InputType, its AutoComplete an InputAutoCompleteValue, a form's Method a FormMethod. A Label names a control through For and the control's Id, so clicking the label focuses the control and screen readers announce it."),
		Paragraph("Set an input's Type first. Methods that apply to some types only, such as Checked for checkboxes and Max for numbers and dates, write nothing until the type allows them. The form below sends its values back to this page, which ignores them; a real app points Action at a route of its own."),
		Example("A sign-up form", signUpForm),
		Example("Choices and ranges", choicesAndRanges),
		Note("Known gaps: Form accepts only other forms as constructor children, so add controls with Children on its Element, as the examples do. Label, Legend, Meter and Progress take exactly one child. An input has Max but no Min, and its Step takes whole numbers only."),
		RelatedLinks(
			RelatedLink{Title: "Every element, with its attribute methods", Path: "/elements/every-element"},
			RelatedLink{Title: "How elements work", Path: "/elements/"},
		),
	)
}
