package state_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raitucarp/gomix"
	"github.com/raitucarp/gomix/addons/hyperscript"
	"github.com/raitucarp/gomix/addons/state"
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// script is what hyperscript reads from component.
func script(component interface{ Element() *element.HtmlElement }) string {
	return component.Element().GetAttribute("_")
}

func expect(t *testing.T, got string, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// A counter compiles to hyperscript's component-scoped variables.
func TestACounterCompilesToComponentScope(t *testing.T) {
	count := state.Number("count", 0)
	holder := state.State(element.Div()).Holds(count)
	minus := state.State(element.Button()).OnClick(count.Subtract(1))
	plus := state.State(element.Button()).OnClick(count.Add(2.5))
	shown := state.State(element.Output()).Shows(count)
	reset := state.State(element.Button()).OnClick(count.Reset(), count.Set(4))

	expect(t, script(holder), "init set ^count to 0 end")
	expect(t, script(minus), "on click decrement ^count by 1 end")
	expect(t, script(plus), "on click increment ^count by 2.5 end")
	expect(t, script(shown), "live set my textContent to ^count end")
	expect(t, script(reset), "on click set ^count to 0 then set ^count to 4 end")
	if !strings.Contains(shown.Render(), ">0</output>") {
		t.Errorf("the output should show the starting count: %s", shown.Render())
	}
}

// A page-wide value is set only while unset, so a swapped page keeps it.
func TestAPageWideValueKeepsWhatTheStoreHolds(t *testing.T) {
	theme := state.Text("theme", "light").AcrossPage()
	holder := state.State(element.Div()).Holds(theme)
	expect(t, script(holder), `init if $theme is null set $theme to "light" end end`)
	expect(t, theme.Set(`say "hi"`).String(), `set $theme to "say \"hi\""`)
}

// Each reaction adds a feature after those the element has.
func TestReactionsAddFeaturesInOrder(t *testing.T) {
	open := state.Flag("open", false)
	name := state.Text("name", "Ann")
	button := state.State(element.Button()).
		Holds(open, name).
		OnClick(open.Toggle()).
		Follows(state.SetAttribute(state.Itself(), "aria-expanded", open)).
		OnChange(name, state.Send("name:changed", state.ElementById("greeting"))).
		OnStart(state.Focus(state.Itself())).
		On(hyperscript.EventKeyDown, state.CancelDefault())
	expect(t, script(button), strings.Join([]string{
		`init set ^open to false then set ^name to "Ann" end`,
		`on click set ^open to not ^open end`,
		`live set @aria-expanded of me to ^open end`,
		`when ^name changes send name:changed to #{"greeting"} end`,
		`init call me.focus() end`,
		`on keydown halt the event's default end`,
	}, "\n"))
}

// A reaction with no changes adds nothing.
func TestAReactionWithNoChangesAddsNothing(t *testing.T) {
	expect(t, script(state.State(element.Button()).OnClick().Follows()), "")
}

// A flag chooses between two changes, such as showing and hiding.
func TestAFlagChoosesBetweenChanges(t *testing.T) {
	open := state.Flag("open", true)
	panel := state.State(element.Div()).Follows(open.Chooses(state.Show(state.Itself()), state.Hide(state.Itself())))
	expect(t, script(panel), "live if ^open remove @hidden from me else add @hidden to me end end")
}

// A list's items are written as JSON, and Remove takes out equal items.
func TestAListWritesItsItemsAsJson(t *testing.T) {
	type item struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}
	cart := state.List[item]("cart").AcrossPage()
	tea := item{Name: "Tea", Price: 2.5}
	expect(t, cart.Append(tea).String(), `call $cart.push({"name":"Tea","price":2.5})`)
	expect(t, cart.Remove(tea).String(), `set $cart to $cart.filter(\ held -> JSON.stringify(held) != JSON.stringify({"name":"Tea","price":2.5}))`)
	expect(t, cart.Clear().String(), `set $cart to []`)
	shown := state.State(element.Output()).Shows(cart.Count())
	expect(t, script(shown), "live set my textContent to $cart.length end")
}

// A bound control starts with the value, and hyperscript keeps them in step.
func TestBindsWritesTheStartingValue(t *testing.T) {
	name := state.Text("name", "Ann")
	agreed := state.Flag("agreed", true)
	field := state.State(element.Input()).Binds(name)
	box := state.State(element.Input()).Binds(agreed)
	expect(t, script(field), "bind ^name to me")
	expect(t, field.Element().GetAttribute("value"), "Ann")
	expect(t, script(box), "bind ^agreed to me")
	if !strings.Contains(box.Render(), "checked") {
		t.Errorf("a set flag should check its box: %s", box.Render())
	}
}

// Names that hyperscript cannot read stop the program as it starts.
func TestBadNamesStopTheProgram(t *testing.T) {
	for name, declare := range map[string]func(){
		"value":     func() { state.Number("2 items", 0) },
		"attribute": func() { state.SetAttribute(state.Itself(), "aria label", state.Flag("open", false)) },
		"event":     func() { state.Send("say hi", state.Itself()) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			declare()
		})
	}
}

// The addon loads hyperscript once, even when hyperscript is added too,
// and the script that starts swapped content.
func TestAddonLoadsHyperscriptOnce(t *testing.T) {
	for name, addons := range map[string][]gomix.AppParam{
		"state alone":            {state.Addon()},
		"hyperscript then state": {hyperscript.Addon(), state.Addon()},
		"state twice":            {state.Addon(), state.Addon()},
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
