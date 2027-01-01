package handbook

import (
	"strings"
	"testing"
)

// Every chapter has its page, and every link between pages goes to a
// chapter.
func TestEveryChapterHasAPageAndEveryLinkLands(t *testing.T) {
	paths := map[string]bool{}
	for _, chapter := range chapters {
		paths[chapter.Path()] = true
	}
	for _, chapter := range chapters {
		page := strings.ReplaceAll(Render(ChapterPage(chapter)), `"`, "")
		for _, piece := range strings.Split(page, "href=")[1:] {
			address := piece[:strings.IndexAny(piece, " >")]
			if strings.HasPrefix(address, "/") && !paths[address] {
				t.Errorf("%s links to %s, which is no chapter", chapter.Slug, address)
			}
		}
	}
}

// The sidebar marks the chapter being read; the pager links its
// neighbours, and the first and last have one each.
func TestNavigation(t *testing.T) {
	sidebar := strings.ReplaceAll(Render(SampleSidebar()), `"`, "")
	if strings.Count(sidebar, "aria-current=page") != 1 || !strings.Contains(sidebar, "href=/configuration/ aria-current=page") {
		t.Errorf("sidebar: %s", sidebar)
	}
	if first := Render(Pager(chapters[0])); strings.Count(first, "href=") != 1 || !strings.Contains(first, "/install/") {
		t.Errorf("first pager: %s", first)
	}
	if middle := Render(Pager(chapters[1])); strings.Count(middle, "href=") != 2 {
		t.Errorf("middle pager: %s", middle)
	}
}

// Markdown becomes headings with ids, a table and code blocks.
func TestMarkdownIsRendered(t *testing.T) {
	page := strings.ReplaceAll(Render(ChapterPage(chapters[2])), `"`, "")
	for _, want := range []string{"<h1 id=configuration", "<table", "kettle.toml", "<h2 id=keys"} {
		if !strings.Contains(page, want) {
			t.Errorf("want %q in the configuration page", want)
		}
	}
}
