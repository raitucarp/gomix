package highlight

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
)

// matchOptions are the ways a query can match.
type matchOptions struct {
	ignoreCase bool
	wholeWords bool
	firstOnly  bool
}

// matches returns the start and end of every match of the queries in text,
// in order and without overlaps. Longer queries win where two start at the
// same place.
func matches(text string, queries []string, options matchOptions) [][]int {
	var alternatives []string
	for _, query := range queries {
		if query != "" {
			alternatives = append(alternatives, query)
		}
	}
	if len(alternatives) == 0 {
		return nil
	}
	slices.SortStableFunc(alternatives, func(first, second string) int {
		return cmp.Compare(len(second), len(first))
	})
	for index, alternative := range alternatives {
		alternatives[index] = regexp.QuoteMeta(alternative)
	}

	pattern := "(?:" + strings.Join(alternatives, "|") + ")"
	if options.wholeWords {
		pattern = `\b` + pattern + `\b`
	}
	if options.ignoreCase {
		pattern = "(?i)" + pattern
	}
	limit := -1
	if options.firstOnly {
		limit = 1
	}
	return regexp.MustCompile(pattern).FindAllStringIndex(text, limit)
}
