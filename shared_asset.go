package gomix

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/svg"
)

// sharedAssetFolder is where a site keeps the stylesheets, scripts and
// drawings its pages share: stylesheets in css/, scripts in js/ and sprites
// of drawings in svg/.
const sharedAssetFolder = "/public/"

// sharedAssetHash is how many hexadecimal digits of a file's hash name it
// at first: 48 bits, ample for the files of a site. Digits rather than
// base 64 keep names apart on file systems that ignore letter case.
const sharedAssetHash = 12

// sharedAssetCache lets a browser keep a shared file for a year without
// asking again: its address names its contents, so it never changes.
const sharedAssetCache = "public, max-age=31536000, immutable"

// assetKind is a kind of shared file: the folder it is kept in, its
// extension and its media type.
type assetKind struct {
	folder    string
	extension string
	mediaType string
}

var (
	stylesheetAsset = assetKind{folder: "css/", extension: ".css", mediaType: "text/css"}
	scriptAsset     = assetKind{folder: "js/", extension: ".js", mediaType: "text/javascript"}
	spriteAsset     = assetKind{folder: "svg/", extension: ".svg", mediaType: "image/svg+xml"}
)

// sharedAsset is a shared file's media type and minified contents.
type sharedAsset struct {
	kind     assetKind
	contents []byte
}

// sharedAssets holds every shared file pages have linked, by address.
var sharedAssets = struct {
	sync.RWMutex
	byAddress map[string]sharedAsset
}{byAddress: map[string]sharedAsset{}}

// assetMinifier minifies shared stylesheets, scripts and sprites. It is
// safe for concurrent use.
var assetMinifier = newAssetMinifier()

func newAssetMinifier() *minify.M {
	minifier := minify.New()
	minifier.AddFunc(stylesheetAsset.mediaType, css.Minify)
	minifier.AddFunc(scriptAsset.mediaType, js.Minify)
	minifier.AddFunc(spriteAsset.mediaType, svg.Minify)
	return minifier
}

// share keeps contents, minified, as a file pages share, and returns its
// address, named by a hash of the minified contents: pages needing the
// same CSS or script link the same file, a browser loads it once, and a
// file never changes once written. Should two contents ever share a
// name, the later one takes a longer name.
func share(kind assetKind, contents string) string {
	minified, err := assetMinifier.String(kind.mediaType, contents)
	if err != nil {
		minified = contents
	}
	sum := sha256.Sum256([]byte(minified))
	hash := hex.EncodeToString(sum[:])

	sharedAssets.Lock()
	defer sharedAssets.Unlock()
	for digits := sharedAssetHash; ; digits += 4 {
		address := sharedAssetFolder + kind.folder + hash[:digits] + kind.extension
		kept, found := sharedAssets.byAddress[address]
		if !found {
			sharedAssets.byAddress[address] = sharedAsset{kind: kind, contents: []byte(minified)}
			return address
		}
		if string(kept.contents) == minified {
			return address
		}
	}
}

// serveSharedAsset serves a shared file a page has linked.
func serveSharedAsset(w http.ResponseWriter, r *http.Request) {
	sharedAssets.RLock()
	asset, found := sharedAssets.byAddress[r.URL.Path]
	sharedAssets.RUnlock()
	if !found {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", asset.kind.mediaType+"; charset=utf-8")
	w.Header().Set("Cache-Control", sharedAssetCache)
	w.Write(asset.contents)
}

// writeSharedAssets writes every shared file into the static site, once
// its pages are written.
func writeSharedAssets(directory string) {
	sharedAssets.RLock()
	defer sharedAssets.RUnlock()
	addresses := make([]string, 0, len(sharedAssets.byAddress))
	for address := range sharedAssets.byAddress {
		addresses = append(addresses, address)
	}
	sort.Strings(addresses)
	for _, address := range addresses {
		destination := filepath.Join(directory, filepath.FromSlash(address))
		if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
			log.Printf("Failed to create directory %s: %v\n", filepath.Dir(destination), err)
			continue
		}
		if err := os.WriteFile(destination, sharedAssets.byAddress[address].contents, 0644); err != nil {
			log.Printf("Failed to write file %s: %v\n", destination, err)
			continue
		}
	}
	log.Printf("Generated: %d shared stylesheets, scripts and sprites in %s\n", len(addresses), filepath.Join(directory, filepath.FromSlash(sharedAssetFolder)))
}
