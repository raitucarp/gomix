// Command chat serves Northwind's support chat on port 3000. It needs the
// server: htmx asks it for every message and answer.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/chat -tidy=false

func main() {
	App(
		Name("Northwind support"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
