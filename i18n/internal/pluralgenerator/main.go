// Command pluralgenerator writes the plural rules of i18n from the Unicode
// CLDR: which plural category each language takes for a number, into
// plural_rules.go, and the CLDR's sample numbers of each category, which
// the tests check the rules against, into plural_rule_samples_test.go.
//
// It reads the JSON edition of the CLDR, by default the release tagged on
// GitHub, or a copy on disk:
//
//	go run ./internal/pluralgenerator
//	go run ./internal/pluralgenerator -source ../cldr-json/cldr-json
package main

import (
	"flag"
	"log"
	"path/filepath"
)

// cldrRelease is the CLDR release the rules come from.
const cldrRelease = "48.2.0"

func main() {
	source := flag.String("source", "https://raw.githubusercontent.com/unicode-org/cldr-json/"+cldrRelease+"/cldr-json", "the cldr-json folder: a URL or a path on disk")
	output := flag.String("output", ".", "the folder of the i18n package")
	flag.Parse()
	languages, err := readPluralRules(*source)
	if err != nil {
		log.Fatal(err)
	}
	ruleSets, err := groupRuleSets(languages)
	if err != nil {
		log.Fatal(err)
	}
	if err := writeRules(filepath.Join(*output, "plural_rules.go"), ruleSets); err != nil {
		log.Fatal(err)
	}
	if err := writeSamples(filepath.Join(*output, "plural_rule_samples_test.go"), languages); err != nil {
		log.Fatal(err)
	}
}
