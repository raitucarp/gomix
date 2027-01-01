// Command poll serves the poll. Voting needs the server; a static build
// with -ssg writes the ballot and an empty page of results.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/poll -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Show of hands"),
		Features(Logger()),
		Web(Routes()...),
		serve(*static),
	)
}

// serve writes the static site into ./dist, or serves the poll on port
// 3000.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(3000)
}
