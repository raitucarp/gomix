package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// pluralsPath is where the cardinal plural rules are in the cldr-json
// folder.
const pluralsPath = "cldr-core/supplemental/plurals.json"

// rulePrefix opens the key of each category's rule in plurals.json.
const rulePrefix = "pluralRule-count-"

// languageRules are the cardinal plural rules of a language, as the CLDR
// has them.
type languageRules struct {
	// tag is the language's BCP 47 tag, as the CLDR files it.
	tag string
	// categories are the rule of each category the language takes, by
	// the category's CLDR name, such as one.
	categories map[string]categoryRule
}

// categoryRule is when a language takes a plural category, and the CLDR's
// sample numbers of it.
type categoryRule struct {
	// condition is the rule, such as i = 1 and v = 0; it is empty for
	// other.
	condition string
	// integers and decimals are the sample numbers, such as 0, 2~16, 100.
	integers, decimals string
}

// pluralsFile is the part of plurals.json the generator reads.
type pluralsFile struct {
	Supplemental struct {
		Cardinal map[string]map[string]string `json:"plurals-type-cardinal"`
	} `json:"supplemental"`
}

// readPluralRules reads every language's cardinal plural rules from the
// cldr-json folder at source, a URL or a path on disk, in the order of
// their tags.
func readPluralRules(source string) ([]languageRules, error) {
	content, err := fetch(source, pluralsPath)
	if err != nil {
		return nil, err
	}
	var file pluralsFile
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", pluralsPath, err)
	}
	var languages []languageRules
	for tag, rules := range file.Supplemental.Cardinal {
		language := languageRules{tag: tag, categories: map[string]categoryRule{}}
		for key, rule := range rules {
			category, isRule := strings.CutPrefix(key, rulePrefix)
			if !isRule {
				return nil, fmt.Errorf("%s: %s has an unknown key %s", pluralsPath, tag, key)
			}
			language.categories[category] = splitSamples(rule)
		}
		languages = append(languages, language)
	}
	sort.Slice(languages, func(first, second int) bool { return languages[first].tag < languages[second].tag })
	return languages, nil
}

// splitSamples parts a rule such as n = 1 @integer 1 @decimal 1.0, 1.00
// into its condition and its integer and decimal samples.
func splitSamples(rule string) categoryRule {
	condition, samples, _ := strings.Cut(rule, "@")
	read := categoryRule{condition: strings.TrimSpace(condition)}
	if samples == "" {
		return read
	}
	for _, part := range strings.Split("@"+samples, "@")[1:] {
		kind, numbers, _ := strings.Cut(part, " ")
		switch kind {
		case "integer":
			read.integers = strings.TrimSpace(numbers)
		case "decimal":
			read.decimals = strings.TrimSpace(numbers)
		}
	}
	return read
}

// fetch reads the file at path, relative to the cldr-json folder at
// source, from the web or from disk.
func fetch(source, path string) ([]byte, error) {
	if !strings.HasPrefix(source, "https://") {
		return os.ReadFile(filepath.Join(source, filepath.FromSlash(path)))
	}
	response, err := http.Get(source + "/" + path)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", path, response.Status)
	}
	return io.ReadAll(response.Body)
}
