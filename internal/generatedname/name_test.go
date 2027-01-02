package generatedname

import (
	"strconv"
	"strings"
	"testing"
)

// A page numbers its names from 1, in the order they first come in its
// texts, however many names the program declared before.
func TestPageNumbersItsNamesInTheOrderTheyCome(t *testing.T) {
	for range 3 {
		New("Warmup")
	}
	numbering := StartPage("/tickets")
	letters := addressLetters("/tickets")
	class, event := New("Class"), New("Event")
	stylesheet := numbering.Rewrite("." + class + "{color:red}")
	markup := numbering.Rewrite(`<div class="` + class + `" _="on ` + event + ` add .` + class + `"></div>`)
	if want := ".gomixClass" + letters + "1{color:red}"; stylesheet != want {
		t.Errorf("stylesheet: %s, want %s", stylesheet, want)
	}
	if want := `<div class="gomixClass` + letters + `1" _="on gomixEvent` + letters + `2 add .gomixClass` + letters + `1"></div>`; markup != want {
		t.Errorf("markup: %s, want %s", markup, want)
	}
}

// Names declared before the page started keep the number they were
// declared with, led by a zero, which no number of the page's own has.
func TestNamesDeclaredBeforeThePageKeepTheirNumber(t *testing.T) {
	shared := New("Event")
	number := strings.TrimPrefix(Lasting(shared), "gomixEvent")
	numbering := StartPage("/")
	own := New("Event")
	got := numbering.Rewrite(own + " " + shared)
	if want := "gomixEvent" + addressLetters("/") + "1 gomixEvent" + number; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if !strings.HasPrefix(number, "0") {
		t.Errorf("a name declared before the page is written %s, not led by a zero", number)
	}
}

// A name put in lower case is numbered all the same.
func TestLowerCaseNamesAreNumbered(t *testing.T) {
	numbering := StartDocument()
	name := New("Machine")
	got := numbering.Rewrite("[data-" + strings.ToLower(name) + "] " + name)
	if got != "[data-gomixmachine1] gomixMachine1" {
		t.Errorf("got %s", got)
	}
}

// Each page's own names start with letters of its address, the same for
// the same address and seldom for two.
func TestPagesOfOtherAddressesShareNoName(t *testing.T) {
	numbered := func(address string) string {
		numbering := StartPage(address)
		return numbering.Rewrite(New("Element"))
	}
	if numbered("/tickets") != numbered("/tickets") {
		t.Errorf("one address numbers a name as %s and %s", numbered("/tickets"), numbered("/tickets"))
	}
	if numbered("/tickets") == numbered("/timetable") {
		t.Errorf("two addresses both number a name as %s", numbered("/tickets"))
	}
}

// Text holding the marker without a number is left as it is.
func TestTheMarkerAloneIsNoName(t *testing.T) {
	for _, text := range []string{marker, marker + "12", marker + "-" + strings.Repeat("1", digits)} {
		if got := StartPage("/").Rewrite(text); got != text {
			t.Errorf("%q became %q", text, got)
		}
	}
}

// Lasting writes every name with the number it was declared with.
func TestLastingWritesTheDeclaredNumber(t *testing.T) {
	name := New("Class")
	got := Lasting(name)
	number, err := strconv.ParseInt(strings.TrimPrefix(got, "gomixClass0"), 10, 64)
	if err != nil || number != declared.Load() {
		t.Errorf("got %s, the counter is at %d", got, declared.Load())
	}
	if Contains(got) {
		t.Errorf("%s still holds a placeholder", got)
	}
}

// Texts alike but for their names hash alike, and their names tell them
// apart, as the page numbers them.
func TestHashableTextsAreAlikeButForTheirNames(t *testing.T) {
	first, second := New("Class"), New("Class")
	hashedFirst, namesFirst := Hashable("." + first + " ." + first)
	hashedSecond, namesSecond := Hashable("." + second + " ." + second)
	if hashedFirst != hashedSecond {
		t.Errorf("%s and %s hash apart", hashedFirst, hashedSecond)
	}
	if namesFirst == namesSecond {
		t.Errorf("both name %s", namesFirst)
	}
	want := "-" + strings.TrimPrefix(Lasting(first), "gomixClass")
	if got := StartPage("/").Rewrite(namesFirst); got != want {
		t.Errorf("the names are numbered %s, not %s", got, want)
	}
	if hashed, names := Hashable("plain text"); hashed != "plain text" || names != "" {
		t.Errorf("plain text hashes as %q with names %q", hashed, names)
	}
}

// Numbering a large page's markup costs little beside rendering it.
func BenchmarkRewriteLargePage(b *testing.B) {
	since := declared.Load()
	var page strings.Builder
	for index := range 2000 {
		name := New("Element")
		page.WriteString(`<section id="` + name + `" class="css-1a2b3c4d"><p>Paragraph ` + strconv.Itoa(index) + ` of a long page of documentation, with words enough to fill a line or two.</p><button _="on click toggle @hidden on #` + name + `">Toggle</button></section>`)
	}
	markup := page.String()
	b.SetBytes(int64(len(markup)))
	for b.Loop() {
		numbering := &PageNumbering{since: since, letters: addressLetters("/"), numbers: map[int64]int64{}}
		numbering.Rewrite(markup)
	}
}

// A page without names is looked through once and returned as it is.
func BenchmarkRewriteLargePageWithoutNames(b *testing.B) {
	markup := strings.Repeat(`<section class="css-1a2b3c4d"><p>Paragraph of a long page of documentation, with words enough to fill a line or two.</p></section>`, 4000)
	b.SetBytes(int64(len(markup)))
	for b.Loop() {
		StartPage("/").Rewrite(markup)
	}
}
