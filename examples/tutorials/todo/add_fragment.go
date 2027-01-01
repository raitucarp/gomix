package todo

import "net/http"

// addFragment answers the add form with addTask.
func addFragment(fragment *Fragment) IsComponent {
	return addTask(fragment.Request())
}

// addTask adds the task the form sent. A good title becomes a task: the
// answer is the task, which htmx appends to the list, with a fresh form
// and the new count out of band. A refused title adds nothing to the list:
// the answer is only the form with its problem, out of band.
func addTask(request *http.Request) IsComponent {
	title, problem := checkTitle(request.FormValue(titleField))
	if problem != "" {
		return Htmx(AddForm(problem)).SwapOutOfBand()
	}
	task := tasks.Add(title)
	return HtmlFragment(
		TaskItem(task),
		Htmx(AddForm("")).SwapOutOfBand(),
		remainingOutOfBand(),
	)
}
