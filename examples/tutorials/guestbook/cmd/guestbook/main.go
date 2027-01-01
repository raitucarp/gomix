// Command guestbook serves the guestbook on port 3000. It has no static
// build: signing needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/guestbook -tidy=false

func main() {
	App(
		Name("The Lantern Museum guestbook"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
