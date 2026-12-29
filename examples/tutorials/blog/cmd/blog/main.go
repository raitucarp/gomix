// Command blog serves the blog, or writes it as a static site with -ssg.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=examples/tutorials/blog -tidy=false

import "flag"

func main() {
	static := flag.Bool("ssg", false, "write the static site into ./dist")
	flag.Parse()

	App(
		Name("Field Notes"),
		Web(Routes()...),
		serve(*static),
	)
}

// serve writes the static site into ./dist, or serves the blog on port 3000.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(3000)
}
