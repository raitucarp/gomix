package state

import (
	"strings"
	"testing"

	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ferryStatus is a set of options for the choice tests.
type ferryStatus string

const (
	boarding ferryStatus = "boarding"
	crossing ferryStatus = "crossing"
	arrived  ferryStatus = "arrived"
)

// stall is an item for the list tests.
type stall struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func mustContain(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func mustNotContain(t *testing.T, got string, unwanted ...string) {
	t.Helper()
	for _, want := range unwanted {
		if strings.Contains(got, want) {
			t.Errorf("unexpected %q in\n%s", want, got)
		}
	}
}

// A choice is written as JSON and compared with is.
func TestAChoiceSetsAndComparesOptions(t *testing.T) {
	status := Choice(boarding)
	s := status.HyperscriptExpression()
	expect(t, featuresOf(State(element.Div()).Holds(status)), `init set `+s+` to "boarding" end`)
	expect(t, status.Set(crossing).HyperscriptCommand(), `set `+s+` to "crossing"`)
	expect(t, status.Reset().HyperscriptCommand(), `set `+s+` to "boarding"`)
	expect(t, status.Is(arrived).HyperscriptExpression(), s+` is "arrived"`)
	shown := State(element.Output()).Shows(status)
	mustContain(t, shown.Render(), ">boarding</output>")
}

// A list starts with its items, and its count with their number.
func TestAListStartsWithItsItems(t *testing.T) {
	stalls := List(stall{1, "Bakery"}, stall{2, "Dairy"})
	l := stalls.HyperscriptExpression()
	expect(t, featuresOf(State(element.Div()).Holds(stalls)), `init set `+l+` to [{"id": 1, "name": "Bakery"}, {"id": 2, "name": "Dairy"}] end`)
	mustContain(t, State(element.Output()).Shows(stalls.Count()).Render(), ">2</output>")
}

// A list knows whether it includes an item, and Toggle adds or takes it.
func TestAListIncludesTogglesAndLacks(t *testing.T) {
	bakery := stall{1, "Bakery"}
	stalls := List(bakery)
	l := stalls.HyperscriptExpression()
	includes := stalls.Includes(bakery)
	mustContain(t, includes.HyperscriptExpression(), l+`.some(\ `, ` is JSON.stringify({"id": 1, "name": "Bakery"}))`)
	if !includes.(startingTruth).startsTrue() || stalls.Lacks(bakery).(startingTruth).startsTrue() {
		t.Error("the list starts with the bakery")
	}
	if stalls.Includes(stall{2, "Dairy"}).(startingTruth).startsTrue() {
		t.Error("the list starts without the dairy")
	}
	mustContain(t, stalls.Lacks(bakery).HyperscriptExpression(), "not "+l+".some(")
	mustContain(t, stalls.Toggle(bakery).HyperscriptCommand(), "if "+l+".some(", " then set "+l+" to "+l+".filter(", " else call "+l+`.push({"id": 1, "name": "Bakery"}) end`)
}

// ShowsWhen hides with the hidden attribute, from the start when the
// server knows the test starts false.
func TestShowsWhenHidesWithTheHiddenAttribute(t *testing.T) {
	open := Flag(false)
	o := open.HyperscriptExpression()
	panel := State(element.Div()).ShowsWhen(open)
	expect(t, featuresOf(panel), "live show me with *hidden when "+o+" end")
	mustContain(t, panel.Render(), `hidden=""`)

	closed := State(element.Div()).ShowsWhen(open.Not())
	expect(t, featuresOf(closed), "live show me with *hidden when not "+o+" end")
	mustNotContain(t, closed.Render(), `hidden=""`)

	count := Number(0)
	unknown := State(element.Div()).ShowsWhen(count.Value().IsGreaterThan(hyperscript.Number(0)))
	mustNotContain(t, unknown.Render(), `hidden=""`)
}

// RendersWhen keeps the children in a template and morphs them in and
// out, writing them from the start unless the test starts false.
func TestRendersWhenKeepsTheChildrenInATemplate(t *testing.T) {
	open := Flag(true)
	o := open.HyperscriptExpression()
	dialog := State(element.Div(element.P(element.Text("Heavy")))).RendersWhen(open)
	features := featuresOf(dialog)
	mustContain(t, features, "live if "+o+" then morph me to (#{", ".outerHTML + #{", ".innerHTML) else morph me to #{", ".outerHTML end end")
	expectCount(t, dialog.Render(), "<p>Heavy</p>", 2)
	mustContain(t, dialog.Render(), "<template")

	shut := State(element.Div(element.P(element.Text("Heavy")))).RendersWhen(open.Not())
	expectCount(t, shut.Render(), "<p>Heavy</p>", 1)
	mustContain(t, shut.Render(), "<template")

	if strings.Contains(dialog.Render(), "fragment") {
		t.Errorf("fragments should be written as their children: %s", dialog.Render())
	}
}

// RendersWhen writes a fragment's children, not the fragment.
func TestRendersWhenWritesAFragmentsChildren(t *testing.T) {
	holder := State(element.Div(element.Fragment(element.P(element.Text("one")), element.P(element.Text("two"))))).RendersWhen(Flag(true))
	rendered := components.Render(holder.Component())
	expectCount(t, rendered, "<p>one</p>", 2)
	mustNotContain(t, rendered, "<fragment")
}

// RendersWhen's children are elements of the page, so the page styles
// them: their utility styles become classes in both copies.
func TestRendersWhenChildrenAreStyled(t *testing.T) {
	styled := element.P(element.Text("Heavy"))
	styled.Element().Data("style-default", "display:flex")
	styled.Element().Data("classname", "css-test")
	holder := State(element.Div(styled)).RendersWhen(Flag(true))
	components.ExtractCSS(holder.Component())
	expectCount(t, holder.Render(), `<p class="css-test">Heavy</p>`, 2)
}

// Matches writes every branch, shows the starting one and hides the
// others, and Otherwise shows while no case matches.
func TestMatchesShowsTheChosenBranch(t *testing.T) {
	status := Choice(crossing)
	s := status.HyperscriptExpression()
	banner := State(element.Div()).Matches(status.Cases(
		Case(boarding, element.P(element.Text("Boarding"))),
		Case(crossing, element.P(element.Text("Crossing"))),
	).Otherwise(element.P(element.Text("Unknown"))))
	rendered := banner.Render()
	mustContain(t, rendered,
		`<p hidden="" _="live show me with *hidden when `+s+` is &#34;boarding&#34; end">Boarding</p>`,
		`<p _="live show me with *hidden when `+s+` is &#34;crossing&#34; end">Crossing</p>`,
		`<p hidden="" _="live show me with *hidden when not ((`+s+` is &#34;boarding&#34;) or (`+s+` is &#34;crossing&#34;)) end">Unknown</p>`,
	)
}

// A branch or an item must be one element, to carry its attributes.
func TestBranchesMustBeOneElement(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a fragment branch should stop with a message")
		}
	}()
	State(element.Div()).Matches(Choice(boarding).Cases(Case(boarding, element.Fragment())))
}

// Lists writes the starting items with their keys, and a template that
// writes the same markup from the list as it changes.
func TestListsWritesItemsAndATemplate(t *testing.T) {
	stalls := List(stall{1, "Bakery"}, stall{2, "Dairy & co"})
	l := stalls.HyperscriptExpression()
	market := State(element.Ul()).Lists(stalls.Each(func(item Listed[stall]) components.IsComponent {
		return State(element.Li(
			element.Text(item.Text(func(stall *stall) any { return &stall.Name })),
		)).OnClick(item.Remove())
	}).KeyedBy(func(stall *stall) any { return &stall.Id }).Empty(element.Li(element.Text("No stall today"))))

	rendered := market.Render()
	features := featuresOf(market)
	mustContain(t, features, "live render #{", " with gomixParameter", ": "+l+" then morph me to (#{", ".outerHTML + it) end")
	mustContain(t, rendered,
		`<script type="text/hyperscript-template" id="gomixTemplate`,
		`#for gomixItem`,
		`.name}</li>`,
		`#else`,
		`<li>No stall today</li>`,
		`-1">Bakery</li>`,
		`-2">Dairy &amp; co</li>`,
		`.filter(\ `,
		`is not JSON.stringify({&#34;id&#34;: 1, &#34;name&#34;: &#34;Bakery&#34;})`,
		`is not JSON.stringify(${gomixItem`,
	)
	if strings.Index(rendered, "<script") > strings.Index(rendered, "Bakery</li>") {
		t.Errorf("the template should be the first child: %s", rendered)
	}
	if strings.Count(rendered, "No stall today") != 1 {
		t.Errorf("a list with items writes Empty only in its template: %s", rendered)
	}
}

// An empty list writes Empty from the start.
func TestListsWritesEmptyForAnEmptyList(t *testing.T) {
	stalls := List[stall]()
	market := State(element.Ul()).Lists(stalls.Each(func(item Listed[stall]) components.IsComponent {
		return element.Li(element.Text(item.Text(func(stall *stall) any { return &stall.Name })))
	}).Empty(element.Li(element.Text("No stall today"))))
	expectCount(t, market.Render(), "No stall today", 2)
}

func expectCount(t *testing.T, got string, part string, want int) {
	t.Helper()
	if count := strings.Count(got, part); count != want {
		t.Errorf("%q appears %d times, want %d, in\n%s", part, count, want, got)
	}
}
