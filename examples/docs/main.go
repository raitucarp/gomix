// Command docs serves the gomix documentation site, or generates it as a
// static site with -ssg. Every page registers itself from its package.
package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=addons/modern-normalize,examples/docs/site
//go:generate go run ./internal/referencegenerator -root ../.. -site .

import (
	"flag"

	// The site's pages, each package registering its own.
	_ "github.com/raitucarp/gomix/examples/docs/addon"
	_ "github.com/raitucarp/gomix/examples/docs/component"
	_ "github.com/raitucarp/gomix/examples/docs/designsystem"
	_ "github.com/raitucarp/gomix/examples/docs/guide"
	_ "github.com/raitucarp/gomix/examples/docs/icon"
	_ "github.com/raitucarp/gomix/examples/docs/markup"
	_ "github.com/raitucarp/gomix/examples/docs/page"
	_ "github.com/raitucarp/gomix/examples/docs/reference"
	_ "github.com/raitucarp/gomix/examples/docs/template"
	_ "github.com/raitucarp/gomix/examples/docs/tutorial"
	_ "github.com/raitucarp/gomix/examples/docs/utility"
)

func main() {
	static := flag.Bool("ssg", false, "generate the static site into ./dist")
	flag.Parse()

	App(
		Name("gomix documentation"),
		Features(Logger()),
		Web(
			append(Routes(),
				TitleTemplate("{title} | gomix"),
				WebAddons(ModernNormalizeAddon(), Use()),
			)...,
		),
		serve(*static),
	)
}

// serve generates the static site into ./dist, or serves it on port 8080.
func serve(static bool) AppParam {
	if static {
		return Static("./dist")
	}
	return Port(8080)
}
