package gomix

import "sync"

// sharedInput is what a page gives share: the kind of file and the
// contents before they are minified.
type sharedInput struct {
	kind     assetKind
	contents string
}

// sharedAddresses remembers the address share gave each input, by input.
var sharedAddresses sync.Map

// shareOnce is share, minifying and hashing each input once however many
// pages give it: the pages of a site give the same scripts, and many the
// same stylesheets, and minifying them again for every page took an eighth
// of a static build of the docs. share names a file by its contents and
// keeps every file it named, so it gives the same input the same address
// every time.
func shareOnce(kind assetKind, contents string) string {
	input := sharedInput{kind: kind, contents: contents}
	if address, found := sharedAddresses.Load(input); found {
		return address.(string)
	}
	address := share(kind, contents)
	sharedAddresses.Store(input, address)
	return address
}
