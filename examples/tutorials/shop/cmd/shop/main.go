// Command shop serves the bakery's shop on port 3000. It has no static
// build: the order needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/shop -tidy=false

func main() {
	App(
		Name("Harbour Bakery"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
