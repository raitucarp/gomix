// Command theming serves the themed app, or writes it as a static site
// with -ssg.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/theming -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Tide"),
		Web(Routes()...),
		serve(*static),
	)
}

// serve writes the static site into ./dist, or serves the app on port
// 3000.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(3000)
}
