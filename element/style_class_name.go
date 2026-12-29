package element

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// styleAttributePrefix starts the attributes that hold an element's utility
// styles until the page turns them into CSS.
const styleAttributePrefix = "data-style-"

// styleClassName names the class for the element's utility styles from
// those styles alone: their data-style attributes and the class prefix.
// Elements styled alike therefore share one class, and the page one rule.
//
// The name is 8 hex digits (32 bits) of a SHA-256 hash, which keeps
// collisions unlikely across the distinct styles of a site; a collision
// would make two different styles share one rule.
func (e *HtmlElement) styleClassName() string {
	var styles []html.Attribute
	for _, attribute := range e.node.Attr {
		if strings.HasPrefix(attribute.Key, styleAttributePrefix) {
			styles = append(styles, attribute)
		}
	}
	slices.SortFunc(styles, func(a, b html.Attribute) int { return strings.Compare(a.Key, b.Key) })

	hasher := sha256.New()
	for _, attribute := range styles {
		hasher.Write([]byte(attribute.Key))
		hasher.Write([]byte{'='})
		hasher.Write([]byte(attribute.Val))
		hasher.Write([]byte{'\n'})
	}

	prefix := "css"
	if e.prefixCss != "" {
		prefix = e.prefixCss
	}
	return prefix + "-" + hex.EncodeToString(hasher.Sum(nil))[:8]
}
