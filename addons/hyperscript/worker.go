package hyperscript

import "strings"

// NewWorker declares a web worker: functions that run away from the page,
// so heavy work does not stop it. It needs ExtensionWorker.
func NewWorker() *Worker { return &Worker{name: GeneratedName("Worker")} }

// Worker is a web worker and the functions it runs.
type Worker struct {
	name string
}

// Define says what the worker runs: functions made with Function.Def,
// and JavaScript features. It loads scripts first, by URL. Put the
// definition in a Definitions script.
func (worker *Worker) Define(scripts []string, parts ...Feature) Feature {
	written := "worker " + worker.name
	if len(scripts) > 0 {
		quoted := make([]string, len(scripts))
		for index, url := range scripts {
			quoted[index] = quote(url)
		}
		written += "(" + strings.Join(quoted, ", ") + ")"
	}
	return feature(written + "\n" + features(parts) + "\nend")
}

// Call calls function in the worker; the answer comes back when the
// worker is done, and commands wait for it.
func (worker *Worker) Call(function *Function, arguments ...Expression) Value {
	return plain(worker.name + "." + function.Call(arguments...).source)
}
