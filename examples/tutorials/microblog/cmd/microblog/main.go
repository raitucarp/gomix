// Command microblog serves Ripple on port 3000. It has no static build:
// accounts and posts need the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/microblog -tidy=false

func main() {
	App(
		Name("Ripple"),
		Features(Logger()),
		Web(Routes()...),
		Port(3000),
	)
}
