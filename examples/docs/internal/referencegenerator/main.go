// Command referencegenerator generates the docs site's data from Go
// source, so neither can drift from the code: the API reference of every
// public gomix package (reference/zz_reference.go) and the source of every
// example function of the site's pages (site/zz_examples.go).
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
	if err := writeGoFile(*site+"/reference/zz_reference.go", emitReference(packages)); err != nil {
		log.Fatal(err)
	}

	demos, err := loadDemos(*site, *module)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(*site+"/site/zz_examples.go", emitDemos(demos)); err != nil {
		log.Fatal(err)
	}
}
