// Command dashboard serves the dashboard, or writes it as a static site
// with -ssg. The activity panel's Refresh button needs the server.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/dashboard -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Northwind dashboard"),
		Features(Logger()),
		Web(Routes()...),
		serve(*static),
	)
}

// serve writes the static site into ./dist, or serves the dashboard on
// port 3000.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(3000)
}
