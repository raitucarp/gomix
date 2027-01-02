package gomix

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"maps"
	"slices"
	"strings"
	"sync"
	"text/template"

	"github.com/raitucarp/gomix/components"
)

const (
	// drawingClassPrefix starts the class of a drawing drawn in place from
	// the stylesheet, followed by a hash of the drawing.
	drawingClassPrefix = "gomix-drawing-"
	// drawingBeforeClassPrefix starts the class of an element that shows a
	// drawing from the stylesheet before its content.
	drawingBeforeClassPrefix = "gomix-drawing-before-"
	// drawingClassHash is how many hexadecimal digits of a drawing's hash
	// its class takes at first: 32 bits.
	drawingClassHash = 8
)

// drawingRulesSource is the template of the rules that draw a page's
// drawings from its stylesheet.
//
//go:embed drawing_stylesheet.css
var drawingRulesSource string

var drawingRules = template.Must(template.New("drawings").Parse(drawingRulesSource))

// drawingHashes holds the address of every drawing drawn from a
// stylesheet, by the digits of its hash its classes use, so two drawings
// never share a class: should their hashes ever begin alike, the later
// one takes more digits.
var drawingHashes = struct {
	sync.Mutex
	byDigits map[string]string
}{byDigits: map[string]string{}}

// drawingHash is the hash part of the classes of the drawing at address.
func drawingHash(address string) string {
	sum := sha256.Sum256([]byte(address))
	hash := hex.EncodeToString(sum[:])
	drawingHashes.Lock()
	defer drawingHashes.Unlock()
	for digits := drawingClassHash; ; digits += 2 {
		kept, found := drawingHashes.byDigits[hash[:digits]]
		if !found {
			drawingHashes.byDigits[hash[:digits]] = address
			return hash[:digits]
		}
		if kept == address {
			return hash[:digits]
		}
	}
}

// drawingStylesheet gathers the drawings of a page, or of a part of it,
// that are drawn from the stylesheet.
type drawingStylesheet struct {
	// addresses holds each drawing's address by its hash.
	addresses map[string]string
	// inPlaceHashes and beforeParentHashes are the hashes of the drawings
	// drawn each way.
	inPlaceHashes, beforeParentHashes map[string]bool
}

func newDrawingStylesheet() *drawingStylesheet {
	return &drawingStylesheet{addresses: map[string]string{}, inPlaceHashes: map[string]bool{}, beforeParentHashes: map[string]bool{}}
}

// add records that the drawing at address, whose hash is hash, is drawn
// at place.
func (drawings *drawingStylesheet) add(hash, address string, place components.StylesheetDrawingPlace) {
	drawings.addresses[hash] = address
	if place == components.StylesheetDrawingBeforeParent {
		drawings.beforeParentHashes[hash] = true
	} else {
		drawings.inPlaceHashes[hash] = true
	}
}

// stylesheet returns the rules that draw the gathered drawings, or "" when
// there are none.
func (drawings *drawingStylesheet) stylesheet() string {
	if len(drawings.inPlaceHashes) == 0 && len(drawings.beforeParentHashes) == 0 {
		return ""
	}
	rules := drawingRuleSet{Layer: components.LayerPaint}
	rules.InPlace = strings.Join(selectorsOf(drawingClassPrefix, drawings.inPlaceHashes), ",")
	rules.BeforeParent = strings.Join(selectorsOf(drawingBeforeClassPrefix, drawings.beforeParentHashes), ",")
	for _, hash := range slices.Sorted(maps.Keys(drawings.addresses)) {
		var selectors []string
		if drawings.inPlaceHashes[hash] {
			selectors = append(selectors, "."+drawingClassPrefix+hash)
		}
		if drawings.beforeParentHashes[hash] {
			selectors = append(selectors, "."+drawingBeforeClassPrefix+hash)
		}
		if len(selectors) > 0 {
			rules.Drawings = append(rules.Drawings, drawingRule{Selector: strings.Join(selectors, ","), Address: drawings.addresses[hash]})
		}
	}
	var stylesheet strings.Builder
	if err := drawingRules.Execute(&stylesheet, rules); err != nil {
		return ""
	}
	return stylesheet.String()
}

// drawingRuleSet is what the rules template is filled with.
type drawingRuleSet struct {
	// Layer is the cascade layer the rules go in.
	Layer string
	// InPlace and BeforeParent list the selectors of the drawings drawn
	// each way, separated by commas.
	InPlace, BeforeParent string
	// Drawings holds each drawing's address and the selectors of the
	// elements that show it.
	Drawings []drawingRule
}

// drawingRule says which elements show the drawing at an address.
type drawingRule struct {
	Selector string
	Address  string
}

// Boxes selects the boxes the drawings are painted on, those inside an
// ancestor element, such as a link, or all of them when ancestor is "".
func (rules drawingRuleSet) Boxes(ancestor string) string {
	within := ""
	if ancestor != "" {
		within = ":is(" + ancestor + "," + ancestor + " *)"
	}
	var boxes []string
	if rules.InPlace != "" {
		boxes = append(boxes, within+":is("+rules.InPlace+")")
	}
	if rules.BeforeParent != "" {
		boxes = append(boxes, within+":is("+rules.BeforeParent+")::before")
	}
	return strings.Join(boxes, ",")
}

// selectorsOf is the class selectors of hashes with prefix, sorted.
func selectorsOf(prefix string, hashes map[string]bool) []string {
	selectors := make([]string, 0, len(hashes))
	for _, hash := range slices.Sorted(maps.Keys(hashes)) {
		selectors = append(selectors, "."+prefix+hash)
	}
	return selectors
}
