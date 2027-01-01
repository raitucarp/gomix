package todo

// AddForm is the form that adds a task, showing problem when the last
// title was refused. htmx posts it to the add fragment and puts the answer
// at the end of the task list (SwapBeforeEnd on the list's selector): the
// answer is the new task. The answer also carries a fresh form, which
// takes this one's place out of band, so the field empties.
func AddForm(problem string) IsComponent {
	field := Field(
		FieldLabel(Text("New task")),
		Stack(
			Input().Name(titleField).MaxLength(longestTitle).Placeholder("What is there to do?").AutoComplete("off"),
			Button(LuPlus(), Text("Add")).TypeSubmit().VariantSolid().PaletteTeal(),
		).DirectionRow().Gap(2),
		If(problem != "", FieldErrorText(FieldErrorIcon(), Text(problem))),
	).Required()
	if problem != "" {
		field = field.Invalid()
	}
	form := Form(field).Component().Id(addFormAnchor)
	return Htmx(form).Post(string(addPath)).Target(selectorOf(taskListAnchor)).Swap(HtmxSwapBeforeEnd)
}

// selectorOf picks the element with the identifier anchor, for an htmx
// target.
func selectorOf(anchor string) HtmxSelector {
	return HtmxSelector("#" + anchor)
}
