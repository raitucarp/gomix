package gomix

import "github.com/raitucarp/gomix/internal/boundedcache"

// sharedInputLimit is how many bytes of inputs, with their addresses,
// shareOnce remembers in each of its two generations. It is well above
// what the docs' 3,500 pages give, so a static build minifies each input
// once; a server whose pages give new CSS on every request keeps no more
// than twice as much, dropping the inputs no page has asked for lately.
const sharedInputLimit = 64 << 20

// sharedInput is what a page gives share: the kind of file and the
// contents before they are minified.
type sharedInput struct {
	kind     assetKind
	contents string
}

// sharedAddresses remembers the address share gave each input, by input.
// It weighs an input by its size, so what it holds is bounded in bytes.
var sharedAddresses = boundedcache.New(sharedInputLimit, func(input sharedInput, address string) int {
	return len(input.contents) + len(address)
})

// shareOnce is share, minifying and hashing each input once however many
// pages give it: the pages of a site give the same scripts, the same base
// stylesheet, frame stylesheets and sprites, and each content stylesheet
// once per language, and minifying them again for every page took about
// a seventh of a static build of the docs. share names a file by its
// contents and keeps every file it named, so it gives the same input the
// same address every time, and forgetting an input only costs minifying
// it again.
func shareOnce(kind assetKind, contents string) string {
	input := sharedInput{kind: kind, contents: contents}
	if address, found := sharedAddresses.Get(input); found {
		return address
	}
	address := share(kind, contents)
	sharedAddresses.Put(input, address)
	return address
}
