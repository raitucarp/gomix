package addon

// The keys the saved note keeps its values under in the browser.
const (
	stateNoteKey   StateStorageKey = "gomix-docs-note"
	stateVisitsKey StateStorageKey = "gomix-docs-note-visits"
)

// stateSavedNote is a note kept in the browser between visits, and a count
// of the times the page was opened.
func stateSavedNote() IsComponent {
	note := StateText("").SavedInBrowser(stateNoteKey)
	visits := StateNumber(0).SavedInBrowser(stateVisitsKey)
	return State(Stack(
		Field(
			FieldLabel(Text("A note to yourself")),
			State(Textarea()).Binds(note),
			FieldHelperText(Text("Reload the page, or open it in another tab: the note is still here.")),
		),
		Wrap(
			Text("Times you have opened this page:"),
			State(Badge()).Shows(visits),
		).Gap(2).AlignCenter(),
	).Gap(4)).Holds(note, visits).OnStart(visits.Add(1))
}
