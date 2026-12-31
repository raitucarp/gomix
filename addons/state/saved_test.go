package state

import (
	"testing"

	"github.com/raitucarp/gomix/element"
)

// A saved value starts from what the browser keeps, writes each change
// back as JSON, and reads a change another tab makes.
func TestASavedValueStartsFromTheBrowserAndWritesBack(t *testing.T) {
	const cartKey StorageKey = "cart"
	cart := List[string]().SavedInBrowser(cartKey)
	c := cart.HyperscriptExpression()
	holder := State(element.Div()).Holds(cart)
	stored := `localStorage.getItem("cart")`
	expect(t, featuresOf(holder),
		`init if `+stored+` is not null then set `+c+` to JSON.parse(`+stored+`) else set `+c+` to [] end end`+"\n"+
			`when JSON.stringify(`+c+`) changes call localStorage.setItem("cart", it) end`+"\n"+
			`on storage from window if (event.key is "cart") and (event.newValue is not null) then set `+c+` to JSON.parse(event.newValue) end end`)
}

// A saved page-wide value reads the browser only while the store is empty.
func TestASavedPageWideValueKeepsWhatTheStoreHolds(t *testing.T) {
	const themeKey StorageKey = "theme"
	theme := Text("light").AcrossPage().SavedInBrowser(themeKey)
	name := theme.HyperscriptExpression()
	stored := `localStorage.getItem("theme")`
	holder := State(element.Div()).Holds(theme)
	got := featuresOf(holder)
	want := `init if ` + name + ` is null then if ` + stored + ` is not null then set ` + name + ` to JSON.parse(` + stored + `) else set ` + name + ` to "light" end end end`
	if len(got) < len(want) || got[:len(want)] != want {
		t.Errorf("got  %s\nwant %s...", got, want)
	}
}

// A control bound to a saved value takes the saved value as the page
// starts, rather than writing its own starting text over it.
func TestAControlBoundToASavedValueTakesIt(t *testing.T) {
	const noteKey StorageKey = "note"
	note := Text("").SavedInBrowser(noteKey)
	field := State(element.TextArea()).Binds(note)
	expect(t, featuresOf(field), "bind me to "+note.HyperscriptExpression())
}
