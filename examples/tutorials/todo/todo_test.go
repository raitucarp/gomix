package todo

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The list numbers tasks for good, marks, removes and clears them.
func TestTaskList(t *testing.T) {
	list := NewTaskList("Sweep", "Shop", "Cook")
	if _, found := list.Mark(2, true); !found {
		t.Fatal("mark: want task 2 found")
	}
	if _, found := list.Mark(9, true); found {
		t.Error("mark: want task 9 missing")
	}
	list.Remove(1)
	if added := list.Add("Read"); added.Number != 4 {
		t.Errorf("add: want number 4 after a removal, got %d", added.Number)
	}
	if left := list.Left(); left != 2 {
		t.Errorf("left: want 2, got %d", left)
	}
	list.ClearDone()
	var titles []string
	for _, task := range list.Tasks() {
		titles = append(titles, task.Title)
	}
	if strings.Join(titles, ",") != "Cook,Read" {
		t.Errorf("clear: want Cook,Read, got %v", titles)
	}
}

// A title is trimmed; an empty or overlong one is refused.
func TestCheckTitle(t *testing.T) {
	if title, problem := checkTitle("  Sweep  "); title != "Sweep" || problem != "" {
		t.Errorf("good title: got %q, %q", title, problem)
	}
	if _, problem := checkTitle("   "); problem == "" {
		t.Error("blank title: want a problem")
	}
	if _, problem := checkTitle(strings.Repeat("é", longestTitle+1)); problem == "" {
		t.Error("long title: want a problem, counted in characters")
	}
}

// formRequest is a form request, as htmx sends it.
func formRequest(method string, form url.Values) *http.Request {
	request := httptest.NewRequest(method, "/", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return request
}

// markup renders component without quotes, which the minifier drops where
// it can.
func markup(component IsComponent) string {
	return strings.ReplaceAll(Render(component), `"`, "")
}

// Adding answers with the new task, a fresh form and the count; a refused
// title answers with the form and its problem only.
func TestAddTask(t *testing.T) {
	tasks = NewTaskList()
	added := markup(addTask(formRequest(http.MethodPost, url.Values{titleField: {" Sweep "}})))
	for _, want := range []string{"id=task-1", "Sweep", "id=add-task", "hx-swap-oob=true", "1 task left", "hx-patch=/fragments/tasks/1", "hx-delete=/fragments/tasks/1"} {
		if !strings.Contains(added, want) {
			t.Errorf("added: want %q in %s", want, added)
		}
	}
	refused := markup(addTask(formRequest(http.MethodPost, url.Values{titleField: {""}})))
	if !strings.Contains(refused, "Write what there is to do") || strings.Contains(refused, "task-2") {
		t.Errorf("refused: want the problem and no task, got %s", refused)
	}
}

// PATCH with the checkbox's value marks the task done, without it not
// done; DELETE removes it.
func TestChangeTask(t *testing.T) {
	tasks = NewTaskList("Sweep", "Shop")
	changeTask(1, formRequest(http.MethodPatch, url.Values{doneField: {"on"}}))
	if tasks.Left() != 1 {
		t.Errorf("tick: want 1 left, got %d", tasks.Left())
	}
	changeTask(1, formRequest(http.MethodPatch, url.Values{}))
	if tasks.Left() != 2 {
		t.Errorf("untick: want 2 left, got %d", tasks.Left())
	}
	removed := markup(changeTask(2, formRequest(http.MethodDelete, url.Values{})))
	if strings.Contains(removed, "task-2") || !strings.Contains(removed, "1 task left") {
		t.Errorf("delete: want only the count, got %s", removed)
	}
}
