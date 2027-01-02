package gomix

import (
	"sync"
	"testing"
)

// shareOnce gives each input the address share gives it, the first time
// and every time after, for every kind of shared file, from pages
// rendered in parallel.
func TestShareOnceGivesTheAddressShareGives(t *testing.T) {
	inputs := []sharedInput{
		{kind: stylesheetAsset, contents: ".share-once-test { color : red ; }"},
		{kind: scriptAsset, contents: "// A comment.\nconsole.log( 'share once' );"},
		{kind: spriteAsset, contents: `<svg xmlns="http://www.w3.org/2000/svg"><defs><g id="share-once-test"><path d="M 0 0 L 10 10"></path></g></defs></svg>`},
	}
	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			for _, input := range inputs {
				if got, want := shareOnce(input.kind, input.contents), share(input.kind, input.contents); got != want {
					t.Errorf("shareOnce(%s) = %s, want %s", input.kind.folder, got, want)
				}
			}
		}()
	}
	group.Wait()
}
