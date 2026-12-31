// Command shortener serves the URL shortener on port 3000. It has no
// static build: making and following links needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/shortener -tidy=false

func main() {
	App(
		Name("Snip"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
