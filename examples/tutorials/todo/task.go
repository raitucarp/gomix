package todo

import "strconv"

// Task is one thing to do: its number, which never changes, its title, and
// whether it is done.
type Task struct {
	Number int
	Title  string
	Done   bool
}

// Anchor is the identifier of the task's element on the page, such as
// task-3: the requests about the task swap the element it names.
func (task Task) Anchor() string {
	return "task-" + strconv.Itoa(task.Number)
}

// Address is where requests about the task go.
func (task Task) Address() string {
	return TaskRoute.Href(TaskAddress{Number: task.Number})
}
