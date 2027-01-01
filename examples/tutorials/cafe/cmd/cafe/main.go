// Command cafe serves the café's site on port 3000, or writes it, every
// language included, into ./dist with -ssg.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/cafe -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Warung Pagi"),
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
