package tutorial

func init() {
	Register(DocumentationPage{
		Section: Tutorials,
		Order:   21,
		Slug:    "todo",
		Title:   "Build a todo list",
		Summary: "Add, tick off and delete tasks with htmx: a typed route for each task, one fragment per method, and answers that change only what they touch.",
		Icon:    func() IsComponent { return LuListTodo() },
		Content: todoTutorial,
	})
}

func todoTutorial() IsComponent {
	return Content(
		Headline("Build a todo list"),
		Lead("A list of today's tasks. Type a task and it joins the end of the list; tick it and it fades; delete it and it is gone. Each change is one request, and the server answers with only the part of the page that changed: one task, the count of tasks left, or the form."),
		Paragraph("The finished code is the module examples/tutorials/todo. Its doc.go includes the htmx addon and the Lucide icons, so Htmx, htmx's names prefixed Htmx, and icons such as LuPlus are among the aliases."),
		CodeListing(SourceFile(TodoSource, "doc.go")),

		Subheading("1. Tasks and the list"),
		Paragraph("A task has a number that never changes, a title and whether it is done. Its Anchor is the identifier of its element on the page, and its Address is where requests about it go."),
		CodeListing(SourceFile(TodoSource, "task.go")),
		Paragraph("The list keeps the tasks in the order they were added, behind a mutex. Every change is a method: Add, Mark, Remove and ClearDone. Tasks hands out a copy, and Left counts what is not done."),
		CodeListing(SourceExcerpt(TodoSource, "task_list.go", "TaskList")),
		CodeListing(SourceExcerpt(TodoSource, "task_list.go", "TaskList.Mark")),

		Subheading("2. Addresses and names"),
		Paragraph("The page and the two fragments without variables have constant paths. So do the fields' names and the identifiers of the parts of the page that answers replace."),
		CodeListing(SourceFile(TodoSource, "names.go")),
		Paragraph("Each task has its own address, typed by a route. TaskAddress names the path's variable with a route tag, and the pattern takes digits only, so the path that clears done tasks is not mistaken for a task. Href writes a task's address; Address reads it back from a request."),
		CodeListing(SourceFile(TodoSource, "task_route.go")),

		Subheading("3. Add a task"),
		Paragraph("The form posts to the add fragment. Its target is the task list, picked by its identifier, and SwapBeforeEnd puts the answer at the end of the list instead of replacing it."),
		CodeListing(SourceExcerpt(TodoSource, "add_form.go", "AddForm")),
		preview(TodoAddForm("Write what there is to do.")),
		Paragraph("The server trims the title and checks it, counting characters rather than bytes."),
		CodeListing(SourceExcerpt(TodoSource, "title.go", "checkTitle")),
		Paragraph("A good title answers with three parts. The task goes where the target says, at the end of the list. The fresh form and the count are marked SwapOutOfBand, so htmx puts each in place of the element with the same identifier: the old form, with the text just typed, and the old count. A refused title answers with the form alone, out of band, so nothing joins the list."),
		CodeListing(SourceExcerpt(TodoSource, "add_fragment.go", "addTask")),

		Subheading("4. Tick it off or delete it"),
		Paragraph("Each task is a Card holding a Checkbox and an IconButton. Both send their requests to the task's address, and the answer replaces the task's own element."),
		Paragraph("The checkbox sends PATCH when it changes. Trigger with HtmxChange waits for the change itself, not the click on its label, and IncludeThis sends the checkbox's value: done=on when it is ticked, and nothing when it is not. The button sends DELETE, after Confirm has the browser ask first."),
		CodeListing(SourceExcerpt(TodoSource, "task_item.go", "TaskItem")),
		preview(TodoTaskItem(TodoTask{Number: 1, Title: "Return the library books"})),
		Paragraph("A fragment answers any method, so one route serves both. The fragment reads the task's number from its route, and changeTask does what the method asks. After a delete, the answer holds only the count, out of band: the task's element is swapped for nothing, and it is gone."),
		CodeListing(SourceExcerpt(TodoSource, "task_fragment.go", "taskFragment")),
		CodeListing(SourceExcerpt(TodoSource, "task_fragment.go", "changeTask")),

		Subheading("5. Keep the count right"),
		Paragraph("The count of tasks left sits beside a button that clears the done ones. Every answer carries the count out of band, so whatever changed, it stays right."),
		CodeListing(SourceExcerpt(TodoSource, "remaining.go", "Remaining")),
		preview(TodoRemaining(2)),
		CodeListing(SourceExcerpt(TodoSource, "remaining.go", "remainingOutOfBand")),
		Paragraph("Clearing changes many tasks at once, so its answer is the whole list, which replaces the list on the page."),
		CodeListing(SourceExcerpt(TodoSource, "clear_fragment.go", "clearFragment")),

		Subheading("6. The page"),
		Paragraph("The page draws the list as it stands: the server writes the starting state, and htmx changes it a part at a time afterwards."),
		CodeListing(SourceExcerpt(TodoSource, "home_page.go", "homePage")),
		CodeListing(SourceExcerpt(TodoSource, "task_list_view.go", "taskListView")),

		Subheading("7. Run it"),
		Paragraph("Routes adds htmx, the page and the three fragments. The task route's FragmentPath is its pattern."),
		CodeListing(SourceExcerpt(TodoSource, "routes.go", "Routes")),
		CodeListing(SourceFile(TodoSource, "cmd/todo/main.go")),
		CodeListing(todoRunCommands),
		Paragraph("Add a task, tick one off and watch the count change, then delete one. Open the browser's network panel: each change is one small request, and its answer is a few elements, never the whole page."),
	)
}
