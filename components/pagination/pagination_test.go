package pagination

import (
	"io/fs"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

func TestPageRange(t *testing.T) {
	for _, test := range []struct {
		page, total, sibling, boundary int
		want                           []int
	}{
		{1, 5, 1, 1, []int{1, 2, 3, 4, 5}},
		{1, 7, 1, 1, []int{1, 2, 3, 4, 5, 6, 7}},
		{1, 10, 1, 1, []int{1, 2, 3, 4, 5, 0, 10}},
		{5, 10, 1, 1, []int{1, 0, 4, 5, 6, 0, 10}},
		{10, 10, 1, 1, []int{1, 0, 6, 7, 8, 9, 10}},
		{4, 10, 1, 1, []int{1, 2, 3, 4, 5, 0, 10}},
		{6, 20, 2, 1, []int{1, 0, 4, 5, 6, 7, 8, 0, 20}},
		{10, 20, 1, 2, []int{1, 2, 0, 9, 10, 11, 0, 19, 20}},
	} {
		if got := pageRange(test.page, test.total, test.sibling, test.boundary); !reflect.DeepEqual(got, test.want) {
			t.Errorf("pageRange(%d, %d, %d, %d) = %v, want %v", test.page, test.total, test.sibling, test.boundary, got, test.want)
		}
	}
}

func TestPageRangeKeepsItsLength(t *testing.T) {
	for page := 1; page <= 30; page++ {
		if got := len(pageRange(page, 30, 1, 1)); got != 7 {
			t.Errorf("page %d: %d entries, want 7", page, got)
		}
	}
}

func articles() *RootComponent {
	return Root(240).PageSize(20).Page(5).LinkTo(func(page int) string { return "/articles?page=" + strconv.Itoa(page) })
}

func TestLinksNeedNoScript(t *testing.T) {
	html := articles().Element().Render()
	for _, want := range []string{
		`<nav`, `aria-label="Pagination"`, `href="/articles?page=1"`, `href="/articles?page=12"`,
		`href="/articles?page=4"`, `href="/articles?page=6"`, `aria-current="page"`, `aria-label="Page 5"`,
		`aria-label="Previous page"`, `aria-label="Next page"`, "gomix-pagination__ellipsis",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	for _, unwanted := range []string{"x-data", "x-bind", "<button"} {
		if strings.Contains(html, unwanted) {
			t.Errorf("link pagination has %s:\n%s", unwanted, html)
		}
	}
}

func TestEndsDisableTheirTrigger(t *testing.T) {
	first := articles().Page(1).Element().Render()
	if !strings.Contains(first, `role="link" aria-disabled="true"`) || strings.Contains(first, `href="/articles?page=0"`) {
		t.Errorf("previous link not disabled on the first page:\n%s", first)
	}
	last := Root(30).Page(3).Element().Render()
	if !strings.Contains(last, `disabled=""`) {
		t.Errorf("next button not disabled on the last page:\n%s", last)
	}
}

func TestButtonsCarryTheBehaviour(t *testing.T) {
	html := Root(200).Page(5).Element().Render()
	for _, want := range []string{
		`x-data="gomixPagination({&#34;page&#34;:5,&#34;totalPages&#34;:20,&#34;siblingCount&#34;:1,&#34;boundaryCount&#34;:1})"`,
		`x-modelable="page"`, `x-bind="pageItem"`, `x-bind="ellipsis"`, `x-bind="previous"`, `x-bind="next"`, `data-slot="6"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `x-bind="pageItem"`); got != 7 {
		t.Errorf("%d slots, want 7", got)
	}
}

func TestCompactShowsThePageText(t *testing.T) {
	html := Root(120).Page(3).Compact().Element().Render()
	if !strings.Contains(html, "Page 3 of 12") || strings.Contains(html, `aria-label="Page 4"`) {
		t.Errorf("compact pagination wrong:\n%s", html)
	}
}

func TestPageIsKeptWithinThePages(t *testing.T) {
	if html := Root(25).Page(9).Element().Render(); !strings.Contains(html, `aria-current="page" aria-label="Page 3"`) && !strings.Contains(html, `aria-label="Page 3" aria-current="page"`) {
		t.Errorf("page past the end not clamped:\n%s", html)
	}
}

func TestShortcutsSetTheSameAttributesAsOptions(t *testing.T) {
	long := articles().Variant(Solid).Size(SizeLg).Palette(PaletteBlue).Element().Render()
	short := articles().VariantSolid().SizeLarge().PaletteBlue().Element().Render()
	if long != short {
		t.Errorf("shortcuts differ from options:\n%s\n%s", long, short)
	}
	for _, attribute := range []string{`data-variant="solid"`, `data-size="lg"`, `data-palette="blue"`} {
		if !strings.Contains(short, attribute) {
			t.Errorf("missing %s", attribute)
		}
	}
}

func TestScriptDefinesTheBehaviour(t *testing.T) {
	content, err := fs.ReadFile(scripts, "scripts/gomixPagination.js")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`\bfunction gomixPagination\(`).Match(content) || !strings.Contains(string(content), `Alpine.data("gomixPagination", gomixPagination)`) {
		t.Error("gomixPagination.js does not define and register gomixPagination")
	}
	for _, binding := range []ComponentBinding{pageBinding, ellipsisBinding, previousBinding, nextBinding, pageTextBinding} {
		if !regexp.MustCompile(`(?m)^\s+` + string(binding) + `: \{`).Match(content) {
			t.Errorf("gomixPagination.js lacks the %s binding", binding)
		}
	}
	bundle, err := Script()
	if err != nil || !strings.Contains(bundle, "gomixPagination") {
		t.Errorf("bundle lacks gomixPagination: %v", err)
	}
}

func TestRecipeCSSIsValid(t *testing.T) {
	for _, rule := range recipe.CSS(ThemeDefault) {
		if regexp.MustCompile(`[:;{]\s*;|:\s*}`).MatchString(rule) || strings.Contains(rule, "pxpx") {
			t.Errorf("empty or broken declaration in %q", rule)
		}
		lexer := css.NewParser(parse.NewInputString(rule), false)
		for {
			grammar, _, _ := lexer.Next()
			if grammar == css.ErrorGrammar {
				if err := lexer.Err(); err != nil && err.Error() != "EOF" {
					t.Errorf("invalid CSS %q: %v", rule, err)
				}
				break
			}
		}
	}
	all := strings.Join(recipe.CSS(ThemeDefault), "\n")
	for _, want := range []string{".gomix-pagination__item", `[data-variant="solid"]`, "aria-current"} {
		if !strings.Contains(all, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, all)
		}
	}
}

func TestHiddenSlotsStayHidden(t *testing.T) {
	css := strings.Join(recipe.CSS(ThemeDefault), "\n")
	for _, want := range []string{".gomix-pagination__item:is([hidden]){display:none}", ".gomix-pagination__ellipsis:is([hidden]){display:none}"} {
		if !strings.Contains(css, want) {
			t.Errorf("recipe CSS lacks %s:\n%s", want, css)
		}
	}
}
