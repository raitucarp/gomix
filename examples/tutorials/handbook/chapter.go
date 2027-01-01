package handbook

import (
	"embed"
	"slices"
)

// content holds the handbook's pages, one Markdown file each, built into
// the program so the server and the static build need nothing beside it.
//
//go:embed content/*.md
var content embed.FS

// Chapter is a page of the handbook: its slug, which is its address and
// its file's name, its title, and the part of the handbook it is in.
type Chapter struct {
	Slug, Title, Part string
}

// The parts of the handbook, in order.
const (
	gettingStarted = "Getting started"
	reference      = "Reference"
)

// chapters are the handbook's pages, in reading order. Adding a page is a
// Markdown file and a line here.
var chapters = []Chapter{
	{Slug: "introduction", Title: "Introduction", Part: gettingStarted},
	{Slug: "install", Title: "Install", Part: gettingStarted},
	{Slug: "configuration", Title: "Configuration", Part: reference},
	{Slug: "commands", Title: "Commands", Part: reference},
}

// Path is where the chapter is served: the first at the root, the others
// at their slug.
func (chapter Chapter) Path() string {
	if chapter == chapters[0] {
		return "/"
	}
	return "/" + chapter.Slug + "/"
}

// Source is the chapter's Markdown.
func (chapter Chapter) Source() string {
	source, err := content.ReadFile("content/" + chapter.Slug + ".md")
	if err != nil {
		panic("no page for the chapter " + chapter.Slug)
	}
	return string(source)
}

// neighbours are the chapters before and after, where there are any.
func (chapter Chapter) neighbours() (previous, next *Chapter) {
	index := slices.Index(chapters, chapter)
	if index > 0 {
		previous = &chapters[index-1]
	}
	if index < len(chapters)-1 {
		next = &chapters[index+1]
	}
	return previous, next
}
