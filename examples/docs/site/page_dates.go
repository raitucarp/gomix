package site

import (
	"os/exec"
	"strings"
	"sync"
	"time"
)

// pageDateMark starts a line of the git log that holds a date rather than
// a file.
const pageDateMark = "\x00"

// sourceDates are when each of the site's files last changed, by git, as
// "addon/math.go". A copy of the repository without its whole history
// gives none, since it would date every file by its last commit.
var sourceDates = sync.OnceValue(func() map[string]time.Time {
	dates := map[string]time.Time{}
	shallow, err := exec.Command("git", "rev-parse", "--is-shallow-repository").Output()
	if err != nil || strings.TrimSpace(string(shallow)) != "false" {
		return dates
	}
	log, err := exec.Command("git", "log", "--format=%x00%cI", "--name-only", "--relative", "--", ".").Output()
	if err != nil {
		return dates
	}
	var current time.Time
	for _, line := range strings.Split(string(log), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, pageDateMark):
			current, _ = time.Parse(time.RFC3339, strings.TrimPrefix(line, pageDateMark))
		case line != "" && !current.IsZero():
			if _, found := dates[line]; !found {
				dates[line] = current
			}
		}
	}
	return dates
})

// homePageSources are the files the home page is drawn from.
const homePageSources = "site/landing"

// homePageDate is when the home page last changed: the newest of its
// files. It is zero when git cannot tell.
func homePageDate() time.Time {
	var newest time.Time
	for file, date := range sourceDates() {
		if strings.HasPrefix(file, homePageSources) && date.After(newest) {
			newest = date
		}
	}
	return newest
}

// pageDate is when a page last changed: when its file did, or for a
// section's gallery, the newest of its pages. It is zero when git cannot
// tell.
func pageDate(pages []DocumentationPage, page DocumentationPage) time.Time {
	if page.SourceFile != sectionIndexSource {
		return sourceDates()[page.SourceFile]
	}
	var newest time.Time
	for _, listed := range pagesIn(pages, page.Section) {
		if date := sourceDates()[listed.SourceFile]; date.After(newest) {
			newest = date
		}
	}
	return newest
}
