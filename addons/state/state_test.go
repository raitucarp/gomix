package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// featuresOf is what hyperscript reads from component.
func featuresOf(component interface{ Element() *element.HtmlElement }) string {
	return component.Element().GetAttribute("_")
}

func expect(t *testing.T, got string, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Each value, event and element gets a name of its own, made for it.
func TestNamesAreMadeForEachValue(t *testing.T) {
	first, second := Number(0), Number(0)
	if first.expression() == second.expression() {
		t.Errorf("two numbers share the name %s", first.expression())
	}
	if !strings.HasPrefix(first.expression(), "^gomixNumber") {
		t.Errorf("a number should say what it is: %s", first.expression())
	}
	if !strings.HasPrefix(Event().Name(), "gomixEvent") {
		t.Error("an event should say what it is")
	}
}

// A counter compiles to hyperscript's component-scoped variables.
func TestACounterCompilesToComponentScope(t *testing.T) {
	count := Number(0)
	name := count.expression()
	holder := State(element.Div()).Holds(count)
	minus := State(element.Button()).OnClick(count.Subtract(1))
	plus := State(element.Button()).OnClick(count.Add(2.5))
	shown := State(element.Output()).Shows(count)
	reset := State(element.Button()).OnClick(count.Reset(), count.Set(4))

	expect(t, featuresOf(holder), "init set "+name+" to 0 end")
	expect(t, featuresOf(minus), "on click decrement "+name+" by 1 end")
	expect(t, featuresOf(plus), "on click increment "+name+" by 2.5 end")
	expect(t, featuresOf(shown), "live set my textContent to "+name+" end")
	expect(t, featuresOf(reset), "on click set "+name+" to 0 then set "+name+" to 4 end")
	if !strings.Contains(shown.Render(), ">0</output>") {
		t.Errorf("the output should show the starting count: %s", shown.Render())
	}
}

// A page-wide value is set only while unset, so a swapped page keeps it.
func TestAPageWideValueKeepsWhatTheStoreHolds(t *testing.T) {
	theme := Text("light").AcrossPage()
	name := theme.expression()
	if !strings.HasPrefix(name, "$") {
		t.Errorf("a page-wide value is a global: %s", name)
	}
	holder := State(element.Div()).Holds(theme)
	expect(t, featuresOf(holder), `init if `+name+` is null set `+name+` to "light" end end`)
	expect(t, theme.Set(`say "hi"`).String(), `set `+name+` to "say \"hi\""`)
}

// Each reaction adds a feature after those the element has, and events,
// elements and attributes are Go values.
func TestReactionsAddFeaturesInOrder(t *testing.T) {
	open := Flag(false)
	name := Text("Ann")
	changed := Event()
	greeting := element.Div()
	button := State(element.Button()).
		Holds(open, name).
		OnClick(open.Toggle()).
		Follows(SetAttribute(Itself(), AriaExpanded, open)).
		OnChange(name, Send(changed, Element(greeting))).
		OnStart(Focus(Itself())).
		On(hyperscript.EventKeyDown, CancelDefault()).
		On(changed, open.Set(true))
	id := greeting.Element().GetAttribute("id")
	if !strings.HasPrefix(id, "gomixElement") {
		t.Fatalf("the greeting should be given an id: %q", id)
	}
	o, n, e := open.expression(), name.expression(), changed.Name()
	expect(t, featuresOf(button), strings.Join([]string{
		`init set ` + o + ` to false then set ` + n + ` to "Ann" end`,
		`on click set ` + o + ` to not ` + o + ` end`,
		`live set @aria-expanded of me to ` + o + ` end`,
		`when ` + n + ` changes send ` + e + ` to #{"` + id + `"} end`,
		`init call me.focus() end`,
		`on keydown halt the event's default end`,
		`on ` + e + ` set ` + o + ` to true end`,
	}, "\n"))
}

// A component with an id of its own keeps it.
func TestElementKeepsAnIdTheComponentHas(t *testing.T) {
	results := element.Div()
	results.Element().Id("results")
	expect(t, Element(results).reference, `#{"results"}`)
}

// A reaction with no changes adds nothing.
func TestAReactionWithNoChangesAddsNothing(t *testing.T) {
	expect(t, featuresOf(State(element.Button()).OnClick().Follows()), "")
}

// A flag chooses between two changes, such as showing and hiding.
func TestAFlagChoosesBetweenChanges(t *testing.T) {
	open := Flag(true)
	o := open.expression()
	panel := State(element.Div()).Follows(open.Chooses(Show(Itself()), Hide(Itself())))
	expect(t, featuresOf(panel), "live if "+o+" remove @hidden from me else add @hidden to me end end")
}

// A list's items are written as JSON, and Remove takes out equal items.
func TestAListWritesItsItemsAsJson(t *testing.T) {
	type item struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}
	cart := List[item]().AcrossPage()
	c := cart.expression()
	tea := item{Name: "Tea", Price: 2.5}
	expect(t, cart.Append(tea).String(), `call `+c+`.push({"name":"Tea","price":2.5})`)
	expect(t, cart.Remove(tea).String(), `set `+c+` to `+c+`.filter(\ held -> JSON.stringify(held) != JSON.stringify({"name":"Tea","price":2.5}))`)
	expect(t, cart.Clear().String(), `set `+c+` to []`)
	shown := State(element.Output()).Shows(cart.Count())
	expect(t, featuresOf(shown), "live set my textContent to "+c+".length end")
}

// A bound control starts with the value, and hyperscript keeps them in step.
func TestBindsWritesTheStartingValue(t *testing.T) {
	name := Text("Ann")
	agreed := Flag(true)
	field := State(element.Input()).Binds(name)
	box := State(element.Input()).Binds(agreed)
	expect(t, featuresOf(field), "bind "+name.expression()+" to me")
	expect(t, field.Element().GetAttribute("value"), "Ann")
	expect(t, featuresOf(box), "bind "+agreed.expression()+" to me")
	if !strings.Contains(box.Render(), "checked") {
		t.Errorf("a set flag should check its box: %s", box.Render())
	}
}

// The addon loads hyperscript once, even when hyperscript is added too,
// and the script that starts swapped content.
func TestAddonLoadsHyperscriptOnce(t *testing.T) {
	for name, addons := range map[string][]gomix.AppParam{
		"state alone":            {Addon()},
		"hyperscript then state": {hyperscript.Addon(), Addon()},
		"state twice":            {Addon(), Addon()},
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			gomix.App(
				gomix.Static(directory),
				gomix.Web(
					gomix.WebAddons(addons...),
					gomix.PageAt("/", gomix.PageComponent(func(*gomix.Page) components.IsComponent { return element.Text("hello") })),
				),
			)
			page, err := os.ReadFile(filepath.Join(directory, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(string(page), "_hyperscript.min.js"); got != 1 {
				t.Errorf("hyperscript loaded %d times", got)
			}
			if got := strings.Count(string(page), "gomix:navigated"); got != 1 {
				t.Errorf("the swap script is on the page %d times", got)
			}
		})
	}
}
