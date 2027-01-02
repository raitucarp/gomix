// Command cldrgenerator writes the date data of formatdate from the
// Unicode CLDR: how each language gomix speaks writes a relative time,
// into relative_languages.go.
//
// It reads the JSON edition of the CLDR, by default the release tagged on
// GitHub, or a copy on disk:
//
//	go run ./internal/cldrgenerator
//	go run ./internal/cldrgenerator -source ../cldr-json/cldr-json
package main

import (
	"flag"
	"log"
	"path/filepath"
)

// cldrRelease is the CLDR release the data comes from.
const cldrRelease = "48.0.0"

func main() {
	source := flag.String("source", "https://raw.githubusercontent.com/unicode-org/cldr-json/"+cldrRelease+"/cldr-json", "the cldr-json folder: a URL or a path on disk")
	output := flag.String("output", ".", "the folder of the formatdate package")
	flag.Parse()
	reader := &cldrSource{root: *source}
	var relatives []languageRelative
	for _, language := range languages {
		if language.relative {
			relative, err := readRelative(reader, language)
			if err != nil {
				log.Fatalf("reading the relative times of %s: %v", language.tag, err)
			}
			relatives = append(relatives, relative)
		}
	}
	if err := writeRelatives(filepath.Join(*output, "relative_languages.go"), relatives); err != nil {
		log.Fatal(err)
	}
}
