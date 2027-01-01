package todo

import "net/http"

// taskFragment answers the requests about one task: it reads the task's
// number from the route, and changeTask does the rest.
func taskFragment(fragment *Fragment) IsComponent {
	address, err := TaskRoute.Address(fragment)
	if err != nil {
		return remainingOutOfBand()
	}
	return changeTask(address.Number, fragment.Request())
}

// changeTask does what the request's method asks of the numbered task.
// DELETE removes it; PATCH marks it done when the checkbox sent its value,
// and not done when it sent none. The answer is the task as it now is, or
// nothing when it is gone, and the count out of band.
func changeTask(number int, request *http.Request) IsComponent {
	if request.Method == http.MethodDelete {
		tasks.Remove(number)
		return remainingOutOfBand()
	}
	task, found := tasks.Mark(number, request.FormValue(doneField) != "")
	if !found {
		return remainingOutOfBand()
	}
	return HtmlFragment(TaskItem(task), remainingOutOfBand())
}
