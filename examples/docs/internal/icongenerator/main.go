// Command icongenerator lists the icons of every icon set in the
// repository for the docs site's galleries, so a gallery can never miss an
// icon or name one that does not exist. For each set it writes
// icon/zz_icons_<set>.go, which registers the set's icon functions by Go
// name and the size of its SVG files, from which the gallery's pages are
// cut. It refers to the functions through the icon package's alias.go, so
// gomix alias runs first.
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"
)

func main() {
	root := flag.String("root", "../..", "repository root")
	output := flag.String("out", "icon", "directory of the docs icon package")
	flag.Parse()

	sets, err := loadSets(filepath.Join(*root, "icons"))
	if err != nil {
		log.Fatal(err)
	}
	aliases, err := loadAliases(filepath.Join(*output, "alias.go"))
	if err != nil {
		log.Fatal("run gomix alias first: ", err)
	}
	stale, err := filepath.Glob(filepath.Join(*output, generatedPrefix+"*.go"))
	if err != nil {
		log.Fatal(err)
	}
	for _, path := range stale {
		if err := os.Remove(path); err != nil {
			log.Fatal(err)
		}
	}
	for _, set := range sets {
		source, err := emitSet(set, aliases)
		if err != nil {
			log.Fatal(err)
		}
		if err := writeGoFile(filepath.Join(*output, generatedPrefix+fileName(set.directory)+".go"), source); err != nil {
			log.Fatal(err)
		}
	}
}
