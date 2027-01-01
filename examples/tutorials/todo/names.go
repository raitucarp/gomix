package todo

// The addresses of the page and of the fragments without variables.
const (
	homePath  LocationPath = "/"
	addPath   FragmentPath = "/fragments/tasks"
	clearPath FragmentPath = "/fragments/tasks/done"
)

// The names of the form's fields.
const (
	titleField = "title"
	doneField  = "done"
)

// The identifiers of the parts of the page that answers replace.
const (
	addFormAnchor   = "add-task"
	taskListAnchor  = "tasks"
	remainingAnchor = "remaining"
)

// longestTitle is the longest title accepted, in characters.
const longestTitle = 120
