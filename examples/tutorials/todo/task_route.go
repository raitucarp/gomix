package todo

// TaskAddress is the address of one task: its number, in the path.
type TaskAddress struct {
	Number int `route:"number"`
}

// TaskRoute is the fragment about one task. The method of the request
// says what to do: PATCH marks it done or not, DELETE removes it. The
// number's pattern takes digits only, so /fragments/tasks/done is left to
// its own fragment.
var TaskRoute = NewRoute[TaskAddress]("/fragments/tasks/{number:[0-9]+}")
