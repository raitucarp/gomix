// Command quiz serves the quiz on port 3000. It has no static build: each
// page reads the answers in its address, which needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/quiz -tidy=false

func main() {
	App(
		Name("Night sky quiz"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
