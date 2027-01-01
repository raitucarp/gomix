// Command contacts serves the address book on port 3000. It has no static
// build: searching and changing the book needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/contacts -tidy=false

func main() {
	App(
		Name("Neighbours"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
