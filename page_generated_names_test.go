package gomix

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
	"github.com/raitucarp/gomix/internal/generatedname"
	"github.com/raitucarp/gomix/styles"
)

// sharedEvent is a name declared before any page renders, as a package
// variable of an app's, which its pages and fragments share.
var sharedEvent = generatedname.New("Event")

// namedParts declares names as a page's components do: an id, a class a
// stylesheet styles, and a state attribute utility styles select, as the
// hyperscript and state addons write them.
func namedParts(count int) components.IsComponent {
	parts := element.Div().Element()
	for index := range count {
		class, machine, target := generatedname.New("Class"), generatedname.New("Machine"), generatedname.New("Element")
		attribute := "data-" + strings.ToLower(machine)
		part := element.Div(element.Text(fmt.Sprint("part ", index))).Element()
		part.Id(element.ElementIdentifier(target)).Class(class)
		part.AddAttribute(attribute, "open")
		part.AddAttribute("_", "on "+sharedEvent+" toggle ."+class+" on #"+target)
		part.Style(styles.Data(styles.SelectorParam(strings.ToLower(machine)+`="open"`), styles.CSSProperty("color", "teal")))
		parts.Children(part)
	}
	return parts
}

// namedPage is a page at path whose frame and main content declare names.
func namedPage(path LocationPath, count int) AppParam {
	return PageAt(path, PageComponent(func(page *Page) components.IsComponent {
		return element.Div(namedParts(1), element.Main(namedParts(count)))
	}))
}

// namedApplication has pages and a fragment that declare names.
func namedApplication() *Application {
	return newApplication(Web(
		namedPage("/first", 2),
		namedPage("/second", 5),
		namedPage("/third", 1),
		FragmentAt("/more", FragmentComponent(func(fragment *Fragment) components.IsComponent {
			return namedParts(2)
		})),
	))
}

// renderedPage is the page at path and the contents of the files it links.
func renderedPage(t *testing.T, router http.Handler, path string) string {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK {
		t.Errorf("%s answered %d", path, response.Code)
	}
	body := response.Body.String()
	written := []string{body}
	sharedAssets.RLock()
	for _, address := range linkedAddresses(body) {
		written = append(written, string(sharedAssets.byAddress[address].contents))
	}
	sharedAssets.RUnlock()
	return strings.Join(written, "\n")
}

// A page numbers its names from 1 whatever rendered before it, in its
// markup and its stylesheets alike.
func TestAPageNumbersItsNamesWhateverRenderedBefore(t *testing.T) {
	router := namedApplication().handler()
	first := renderedPage(t, router, "/first")
	renderedPage(t, router, "/second")
	again := renderedPage(t, router, "/first")
	if first != again {
		t.Errorf("the page reads differently after another rendered:\n%s\n\n%s", first, again)
	}
	if generatedname.Contains(first) {
		t.Errorf("a placeholder is left in the page:\n%s", first)
	}
	for _, numbered := range []string{`\[data-gomixmachine[a-z]{6}1=open\]`, ` data-gomixmachine[a-z]{6}1=open`, `id=gomixElement[a-z]{6}[0-9]`, `class="gomixClass[a-z]{6}[0-9]`} {
		if !regexp.MustCompile(numbered).MatchString(first) {
			t.Errorf("the page has no %s:\n%s", numbered, first)
		}
	}
}

// Pages rendered at the same time read as each does rendered alone.
func TestPagesRenderedAtOnceReadAsRenderedAlone(t *testing.T) {
	router := namedApplication().handler()
	paths := []string{"/first", "/second", "/third"}
	alone := map[string]string{}
	for _, path := range paths {
		alone[path] = renderedPage(t, router, path)
	}
	var renders sync.WaitGroup
	for worker := range 8 {
		renders.Go(func() {
			for round := range 6 {
				path := paths[(worker+round)%len(paths)]
				if got := renderedPage(t, router, path); got != alone[path] {
					t.Errorf("%s rendered at once with others reads differently:\n%s\n\n%s", path, got, alone[path])
				}
			}
		})
	}
	renders.Wait()
}

// A fragment's names keep the numbers they were declared with, which a
// page's own never take, and a name declared before both reads the same
// in each.
func TestAFragmentKeepsItsNamesApartFromThePage(t *testing.T) {
	router := namedApplication().handler()
	page := renderedPage(t, router, "/first")
	request := httptest.NewRequest(http.MethodGet, "/more", nil)
	request.Header.Set("HX-Request", "true")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	fragment := response.Body.String()
	if generatedname.Contains(fragment) {
		t.Errorf("a placeholder is left in the fragment:\n%s", fragment)
	}
	if pageOwn := regexp.MustCompile(`gomix(Class|Element|Machine|machine)[a-z]`); pageOwn.MatchString(fragment) {
		t.Errorf("the fragment takes a name of a page's own, %s:\n%s", pageOwn.FindString(fragment), fragment)
	}
	shared := generatedname.Lasting(sharedEvent)
	if !strings.Contains(page, "on "+shared+" ") || !strings.Contains(fragment, "on "+shared+" ") {
		t.Errorf("%s reads differently in the page and the fragment:\n%s\n\n%s", shared, page, fragment)
	}
}

// Pages at other addresses share no name, while the copies of a page in
// other languages share theirs, and the stylesheet of its main content.
func TestOnlyCopiesOfAPageShareItsNames(t *testing.T) {
	router := newApplication(Web(
		SiteLanguages(i18n.English, i18n.Language("id")),
		namedPage("/first", 2),
		namedPage("/second", 2),
	)).handler()
	names := regexp.MustCompile(`gomixElement[a-z]+[0-9]+`)
	first, second := renderedPage(t, router, "/first"), renderedPage(t, router, "/second")
	if shared := names.FindString(first); strings.Contains(second, shared) {
		t.Errorf("both pages name %s", shared)
	}
	english, indonesian := get(t, router, "/first").Body.String(), get(t, router, "/id/first").Body.String()
	if names.FindString(english) != names.FindString(indonesian) {
		t.Errorf("the copies name %s and %s", names.FindString(english), names.FindString(indonesian))
	}
	englishFiles, indonesianFiles := linkedAddresses(english), linkedAddresses(indonesian)
	if englishFiles[len(englishFiles)-1] != indonesianFiles[len(indonesianFiles)-1] {
		t.Errorf("the copies link the main content's stylesheets %v and %v", englishFiles, indonesianFiles)
	}
}

// A message's markup and styles leave no placeholder.
func TestAMessageLeavesNoPlaceholder(t *testing.T) {
	encoded := namedApplication().messageRendering().encodeComponent(namedParts(2))
	if generatedname.Contains(string(encoded.data)) || generatedname.Contains(encoded.styles) {
		t.Errorf("a placeholder is left in the message:\n%s\n%s", encoded.data, encoded.styles)
	}
}
