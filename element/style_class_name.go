package element

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/raitucarp/gomix/internal/generatedname"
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
//
// Styles that name a generated name, such as a state machine's attribute,
// hash without its number, and the class ends with the name, which the
// page numbers: the class then reads the same whatever order pages render
// in, and styles alike but for their names keep classes apart.
func (e *HtmlElement) styleClassName() string {
	var styles []html.Attribute
	for _, attribute := range e.node.Attr {
		if strings.HasPrefix(attribute.Key, styleAttributePrefix) {
			styles = append(styles, attribute)
		}
	}
	slices.SortFunc(styles, func(a, b html.Attribute) int { return strings.Compare(a.Key, b.Key) })

	var written strings.Builder
	for _, attribute := range styles {
		written.WriteString(attribute.Key)
		written.WriteByte('=')
		written.WriteString(attribute.Val)
		written.WriteByte('\n')
	}
	hashed, names := generatedname.Hashable(written.String())
	sum := sha256.Sum256([]byte(hashed))

	prefix := "css"
	if e.prefixCss != "" {
		prefix = e.prefixCss
	}
	return prefix + "-" + hex.EncodeToString(sum[:])[:8] + names
}
