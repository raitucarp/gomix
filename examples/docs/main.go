package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=addons/alpinejs,addons/htmx,addons/modern-normalize

import (
	"embed"
	"flag"
)

const (
	homePath          = LocationPath("/")
	componentListPath = LocationPath("/components/")
	componentsPath    = LocationPath("/components/{component}")
	tutorialsPath     = LocationPath("/tutorials")
)

//go:embed alpine
var alpineGlobal embed.FS

func webSetup() AppParam {
	return Web(
		Layout(
			AppLayout(),
		),
		WebAddons(
			// HtmxAddon("2.0.7"),
			ModernNormalizeAddon(),
			AlpineCollapsePlugin("3.x.x"),
			AlpineCore("3.x.x"),
			AlpineGlobalsEmbed(alpineGlobal),

			UseDisclosureComponents(),
		),

		StyleGlobal(CSS{
			"html": Style(
				BgSlate(950),
				TextWhite(),
				Dark(
					BgSlate(950),
					TextWhite(),
				),
			),
		}),

		TitleTemplate("{title} | gomix Documentation"),

		PageAt(homePath,
			PageTitle("Getting Started"),
			PageComponent(HomeLayout),
		),
		PageAt(componentListPath,
			PageTitle("Components Gallery"),
			PageLayout(ComponentsLayout),
			PageComponent(ComponentsGallery),

			PageAt(componentsPath,
				PageTitle("{component} Component"),
				PageComponent(ComponentContent),
				StaticGenerationPath("/components/list", "/components/link", "/components/stack", "/components/card"),
			),
		),
		PageAt(tutorialsPath,
			PageTitle("Tutorials"),
			PageComponent(TutorialPage),
		),

		NotFoundPage(
			PageTitle("404 Not Found"),
			PageComponent(NotFoundContent),
		),
	)
}

func main() {
	ssg := flag.Bool("ssg", false, "generate the static site into ./dist")
	flag.Parse()

	params := []AppParam{
		Name("gomix Documentation"),
		Features(
			Logger(),
		),
		webSetup(),
	}

	if *ssg {
		params = append(params, Static("./dist"))
	} else {
		params = append(params, Port(8080))
	}

	App(params...)
}
