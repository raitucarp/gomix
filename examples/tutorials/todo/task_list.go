package todo

import (
	"slices"
	"sync"
)

// TaskList keeps the tasks in memory, in the order they were added. A
// mutex guards it, as requests arrive together.
type TaskList struct {
	mutex sync.Mutex
	tasks []Task
	next  int
}

// NewTaskList starts a list with a task for each title.
func NewTaskList(titles ...string) *TaskList {
	list := &TaskList{next: 1}
	for _, title := range titles {
		list.Add(title)
	}
	return list
}

// Add puts a new task at the end of the list and gives it the next number.
func (list *TaskList) Add(title string) Task {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	task := Task{Number: list.next, Title: title}
	list.next++
	list.tasks = append(list.tasks, task)
	return task
}

// Mark sets whether the numbered task is done, and reports whether the
// list has it.
func (list *TaskList) Mark(number int, done bool) (Task, bool) {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	index := list.find(number)
	if index < 0 {
		return Task{}, false
	}
	list.tasks[index].Done = done
	return list.tasks[index], true
}

// Remove deletes the numbered task, if the list has it.
func (list *TaskList) Remove(number int) {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	if index := list.find(number); index >= 0 {
		list.tasks = slices.Delete(list.tasks, index, index+1)
	}
}

// ClearDone deletes every task that is done.
func (list *TaskList) ClearDone() {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	list.tasks = slices.DeleteFunc(list.tasks, func(task Task) bool { return task.Done })
}

// Tasks is a copy of the list, safe to read while others change it.
func (list *TaskList) Tasks() []Task {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	return slices.Clone(list.tasks)
}

// Left counts the tasks not done yet.
func (list *TaskList) Left() int {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	left := 0
	for _, task := range list.tasks {
		if !task.Done {
			left++
		}
	}
	return left
}

// find is the index of the numbered task, or -1. The caller holds the
// mutex.
func (list *TaskList) find(number int) int {
	return slices.IndexFunc(list.tasks, func(task Task) bool { return task.Number == number })
}

// tasks is the app's list, started with a few tasks to show.
var tasks = startingTasks()

// startingTasks is the list the app starts with, one task already done.
func startingTasks() *TaskList {
	list := NewTaskList("Water the ferns", "Return the library books", "Book the bicycle repair")
	list.Mark(1, true)
	return list
}
