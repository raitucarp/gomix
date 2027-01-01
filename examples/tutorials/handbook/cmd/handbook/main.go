// Command handbook serves the handbook on port 3000, or writes it into
// ./dist with -ssg, ready for any static host.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/handbook -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Kettle handbook"),
		Features(Logger()),
		Web(Routes()...),
		serve(*static),
	)
}

// serve writes the static site into ./dist, or serves it on port 3000.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(3000)
}
