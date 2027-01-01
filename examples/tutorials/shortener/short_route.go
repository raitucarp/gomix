package shortener

// ShortAddress is the address of a short link: its code, below /s/.
type ShortAddress struct {
	Code string `route:"code"`
}

// ShortRoute answers every short link. The form's result, the list of
// recent links and the page that follows a link all go through it, so a
// short link always has the shape the route serves.
var ShortRoute = NewRoute[ShortAddress]("/s/{code}")

// homePath is the shortener's form.
const homePath LocationPath = "/"

// targetField is the name of the form's input.
const targetField = "target"
