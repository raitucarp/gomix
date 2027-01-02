// Command cldrgenerator writes the date data of formatdate from the
// Unicode CLDR: how each language gomix speaks writes a Gregorian date,
// into calendar_languages.go, and how it writes a relative time, into
// relative_languages.go.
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
const cldrRelease = "48.2.0"

func main() {
	source := flag.String("source", "https://raw.githubusercontent.com/unicode-org/cldr-json/"+cldrRelease+"/cldr-json", "the cldr-json folder: a URL or a path on disk")
	output := flag.String("output", ".", "the folder of the formatdate package")
	flag.Parse()
	reader := &cldrSource{root: *source}
	var calendars []languageCalendar
	var relatives []languageRelative
	for _, language := range languages {
		calendar, err := readCalendar(reader, language)
		if err != nil {
			log.Fatalf("reading the calendar of %s: %v", language.tag, err)
		}
		calendars = append(calendars, calendar)
		if language.relative {
			relative, err := readRelative(reader, language)
			if err != nil {
				log.Fatalf("reading the relative times of %s: %v", language.tag, err)
			}
			relatives = append(relatives, relative)
		}
	}
	if err := writeCalendars(filepath.Join(*output, "calendar_languages.go"), calendars); err != nil {
		log.Fatal(err)
	}
	if err := writeRelatives(filepath.Join(*output, "relative_languages.go"), relatives); err != nil {
		log.Fatal(err)
	}
}
