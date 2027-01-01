// Command todo serves the todo list on port 3000. It has no static build:
// every change goes to the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/todo -tidy=false

func main() {
	App(
		Name("Tasks"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
