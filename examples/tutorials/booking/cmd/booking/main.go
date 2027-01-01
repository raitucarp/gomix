// Command booking serves the hall's box office on port 3000. It has no
// static build: booking needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/booking -tidy=false

func main() {
	App(
		Name("Riverside Hall"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
