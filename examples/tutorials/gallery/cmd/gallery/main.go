// Command gallery serves the poster shop, or writes it as a static site
// with -ssg, posters included.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/gallery -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Wayfarer Prints"),
		Features(Logger()),
		Web(Routes()...),
		serve(*static),
	)
}

// serve writes the static site into ./dist, or serves the shop on port
// 3000.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(3000)
}
