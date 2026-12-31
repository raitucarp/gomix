package state

import (
	"os"
	"path/filepath"
	"regexp"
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

// Each value gets a name of its own, made for it.
func TestNamesAreMadeForEachValue(t *testing.T) {
	first, second := Number(0), Number(0)
	if first.HyperscriptExpression() == second.HyperscriptExpression() {
		t.Errorf("two numbers share the name %s", first.HyperscriptExpression())
	}
	if !strings.HasPrefix(first.HyperscriptExpression(), "^gomix") {
		t.Errorf("a value of a component is a DOM-scoped variable: %s", first.HyperscriptExpression())
	}
}

// A counter compiles to hyperscript's component-scoped variables.
func TestACounterCompilesToComponentScope(t *testing.T) {
	count := Number(0)
	name := count.HyperscriptExpression()
	holder := State(element.Div()).Holds(count)
	minus := State(element.Button()).OnClick(count.Subtract(1))
	plus := State(element.Button()).OnClick(count.Add(2.5))
	shown := State(element.Output()).Shows(count)
	reset := State(element.Button()).OnClick(count.Reset(), count.Set(4))

	expect(t, featuresOf(holder), "init set "+name+" to 0 end")
	expect(t, featuresOf(minus), "on click decrement "+name+" by 1 end")
	expect(t, featuresOf(plus), "on click increment "+name+" by 2.5 end")
	expect(t, featuresOf(shown), "live set me.textContent to "+name+" end")
	expect(t, featuresOf(reset), "on click set "+name+" to 0 then set "+name+" to 4 end")
	if !strings.Contains(shown.Render(), ">0</output>") {
		t.Errorf("the output should show the starting count: %s", shown.Render())
	}
}

// A page-wide value is set only while unset, so a swapped page keeps it.
func TestAPageWideValueKeepsWhatTheStoreHolds(t *testing.T) {
	theme := Text("light").AcrossPage()
	name := theme.HyperscriptExpression()
	if !strings.HasPrefix(name, "$") {
		t.Errorf("a page-wide value is a global: %s", name)
	}
	holder := State(element.Div()).Holds(theme)
	expect(t, featuresOf(holder), `init if `+name+` is null then set `+name+` to "light" end end`)
	expect(t, theme.Set(`say "hi"`).HyperscriptCommand(), `set `+name+` to "say \"hi\""`)
}

// Each reaction adds a feature after those the element has, and every
// hyperscript command can change a value.
func TestReactionsAddFeaturesInOrder(t *testing.T) {
	open := Flag(false)
	name := Text("Ann")
	changed := hyperscript.NewEvent()
	greeting := element.Div()
	greeting.Element().Id("greeting")
	button := State(element.Button()).
		Holds(open, name).
		OnClick(open.Toggle()).
		Follows(hyperscript.Set(hyperscript.Attribute(hyperscript.AttributeAriaExpanded), open)).
		OnChange(name, hyperscript.Send(changed).To(hyperscript.Element(greeting))).
		OnStart(hyperscript.Focus(hyperscript.Me())).
		On(hyperscript.EventKeyDown, hyperscript.HaltEventDefault()).
		On(changed, open.Set(true))
	o, n, e := open.HyperscriptExpression(), name.HyperscriptExpression(), changed.Name()
	expect(t, featuresOf(button), strings.Join([]string{
		`init set ` + o + ` to false then set ` + n + ` to "Ann" end`,
		`on click set ` + o + ` to not ` + o + ` end`,
		`live set @aria-expanded to ` + o + ` end`,
		`when ` + n + ` changes send ` + e + ` to #{"greeting"} end`,
		`init focus me end`,
		`on keydown halt the event's default end`,
		`on ` + e + ` set ` + o + ` to true end`,
	}, "\n"))
}

// A reaction with no commands adds nothing.
func TestAReactionWithNoCommandsAddsNothing(t *testing.T) {
	expect(t, featuresOf(State(element.Button()).OnClick().Follows()), "")
}

// A flag chooses between two commands, such as showing and hiding.
func TestAFlagChoosesBetweenCommands(t *testing.T) {
	open := Flag(true)
	o := open.HyperscriptExpression()
	panel := State(element.Div()).Follows(open.Chooses(
		hyperscript.Show(hyperscript.Me()).With(hyperscript.VisibilityHidden),
		hyperscript.Hide(hyperscript.Me()).With(hyperscript.VisibilityHidden),
	))
	expect(t, featuresOf(panel), "live if "+o+" then show me with *hidden else hide me with *hidden end end")
}

// A list's items are written as literals, and Remove takes out equal items.
func TestAListWritesItsItemsAsLiterals(t *testing.T) {
	type item struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}
	cart := List[item]().AcrossPage()
	c := cart.HyperscriptExpression()
	tea := item{Name: "Tea", Price: 2.5}
	expect(t, cart.Append(tea).HyperscriptCommand(), `call `+c+`.push({"name": "Tea", "price": 2.5})`)
	removed := cart.Remove(tea).HyperscriptCommand()
	if !strings.HasPrefix(removed, `set `+c+` to `+c+`.filter(\ `) || !strings.HasSuffix(removed, ` is not JSON.stringify({"name": "Tea", "price": 2.5}))`) {
		t.Errorf("remove should filter out equal items: %s", removed)
	}
	expect(t, cart.Clear().HyperscriptCommand(), `set `+c+` to []`)
	shown := State(element.Output()).Shows(cart.Count())
	expect(t, featuresOf(shown), "live set me.textContent to "+c+".length end")
	if !strings.Contains(shown.Render(), ">0</output>") {
		t.Errorf("an empty list shows a count of 0: %s", shown.Render())
	}
}

// A bound control starts with the value, and hyperscript keeps them in step;
// the control is named first, so it takes a value the page starts with.
func TestBindsWritesTheStartingValue(t *testing.T) {
	name := Text("Ann")
	agreed := Flag(true)
	field := State(element.Input()).Binds(name)
	box := State(element.Input()).Binds(agreed)
	expect(t, featuresOf(field), "bind me to "+name.HyperscriptExpression())
	expect(t, field.Element().GetAttribute("value"), "Ann")
	expect(t, featuresOf(box), "bind me to "+agreed.HyperscriptExpression())
	if !strings.Contains(box.Render(), "checked") {
		t.Errorf("a set flag should check its box: %s", box.Render())
	}
}

// Values work with hyperscript's operators and commands.
func TestValuesAreHyperscriptExpressions(t *testing.T) {
	count := Number(1)
	c := count.HyperscriptExpression()
	expect(t, hyperscript.Increment(count).By(hyperscript.Number(2)).HyperscriptCommand(), "increment "+c+" by 2")
	expect(t, count.Value().IsGreaterThan(hyperscript.Number(3)).HyperscriptExpression(), c+" > 3")
}

// sharedScript is the address of a shared script a page links.
var sharedScript = regexp.MustCompile(`src="?(/public/js/[^"> ]+)`)

// The addon loads hyperscript once, even when hyperscript is added too,
// and the script that starts swapped content.
func TestAddonLoadsHyperscriptOnce(t *testing.T) {
	for name, addons := range map[string][]gomix.AppParam{
		"state alone":            {Addon()},
		"hyperscript then state": {hyperscript.Addon(), Addon()},
		"state then hyperscript": {Addon(), hyperscript.Addon(hyperscript.ExtensionWorker)},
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
			// The page's own scripts are shared files it links.
			runs := string(page)
			for _, match := range sharedScript.FindAllStringSubmatch(string(page), -1) {
				script, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(match[1])))
				if err != nil {
					t.Fatal(err)
				}
				runs += string(script)
			}
			if got := strings.Count(runs, "gomix:navigated"); got != 1 {
				t.Errorf("the swap script is on the page %d times", got)
			}
		})
	}
}
