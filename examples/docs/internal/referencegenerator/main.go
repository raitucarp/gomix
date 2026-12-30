// Command referencegenerator generates the docs site's data from Go
// source, so neither can drift from the code: the API reference of every
// public gomix package (reference/packages.go) and the source of every
// example function of the site's pages (site/example_sources.go), and the
// files each page's Code button shows (site/page_sources.go), and the
// utilities that take no argument (utility/utility_functions.go) and a
// constructor call for every element (markup/element_builders.go) and an
// example of every element method (markup/method_examples.go).
package main

import (
	"flag"
	"log"
)

func main() {
	root := flag.String("root", "../..", "repository root")
	site := flag.String("site", ".", "docs module directory")
	module := flag.String("module", "github.com/raitucarp/gomix/examples/docs", "docs module path")
	flag.Parse()

	packages, err := loadReference(*root)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/reference/packages.go", emitReference(packages)); err != nil {
		log.Fatal(err)
	}

	demos, err := loadDemos(*site, *module)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/site/example_sources.go", emitDemos(demos)); err != nil {
		log.Fatal(err)
	}

	sources, err := loadPageSources(*site)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/site/page_sources.go", emitPageSources(sources)); err != nil {
		log.Fatal(err)
	}

	utilities, err := loadUtilityFunctions(*root, *site+"/utility/alias.go")
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/utility/utility_functions.go", emitUtilityFunctions(utilities)); err != nil {
		log.Fatal(err)
	}

	builders, err := loadElementBuilders(*root, *site+"/markup/alias.go")
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/markup/element_builders.go", emitElementBuilders(builders)); err != nil {
		log.Fatal(err)
	}

	examples, err := loadMethodExamples(*root, *site+"/markup/alias.go", builders)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/markup/method_examples.go", emitMethodExamples(examples)); err != nil {
		log.Fatal(err)
	}
}
