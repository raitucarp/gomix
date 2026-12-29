// Command fontgenerator lists every font of the google-fonts addon for the
// docs site's font catalogue, so the catalogue can never miss a font or
// name one that does not exist. It writes addon/font_catalogue.go: each family's
// name and the two Go names that load it and apply it, as the addon
// package's alias.go names them, so gomix alias runs first.
package main

import (
	"flag"
	"log"
	"path/filepath"
)

func main() {
	root := flag.String("root", "../..", "repository root")
	output := flag.String("out", "addon", "directory of the docs addon package")
	flag.Parse()

	fonts, err := loadFonts(filepath.Join(*root, "addons", "google-fonts"))
	if err != nil {
		log.Fatal(err)
	}
	aliases, err := loadAliases(filepath.Join(*output, "alias.go"))
	if err != nil {
		log.Fatal("run gomix alias first: ", err)
	}
	source, err := emitCatalogue(fonts, aliases)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeGoFile(filepath.Join(*output, "font_catalogue.go"), source); err != nil {
		log.Fatal(err)
	}
}
