package styles

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"

	"github.com/raitucarp/gomix/internal/generatedname"
)

// Parameterized variants such as Has, Not, Group, Nth, Data, Aria, Min and
// Supports take their argument from SelectorParam:
//
//	Has(SelectorParam("> img"), Rounded())   // &:has(> img)
//	Data(SelectorParam(`state="open"`), ...) // &[data-state="open"]
//	Min(SelectorParam("30rem"), ...)         // @media (width >= 30rem)
//
// Each distinct argument makes a concrete variant. Its name, used in the
// element's data-style-<name> attribute, is the base name plus a short hash
// of the argument, and the registry maps it back to the full template when
// the CSS is extracted. An argument naming a generated name, such as a
// state machine's attribute, hashes without the name's number and the name
// ends the variant's, so the page numbers it in the class it styles.

var paramVariants = struct {
	sync.RWMutex
	byName     map[string]StyleVariant
	byTemplate map[StyleVariant]paramVariant
}{
	byName:     map[string]StyleVariant{},
	byTemplate: map[StyleVariant]paramVariant{},
}

type paramVariant struct {
	name string
	base StyleVariant
}

// withParams fills the placeholder of a parameterized variant. Several
// parameters are joined with ", ", which forms a selector list for Has,
// Not and In. Variants without a placeholder are returned unchanged.
func withParams(base StyleVariant, params []selectorParam) StyleVariant {
	const placeholder = "..."
	if !strings.Contains(string(base), placeholder) || len(params) == 0 {
		return base
	}

	values := make([]string, len(params))
	for i, p := range params {
		values[i] = strings.TrimSpace(p.value)
	}
	arg := strings.Join(values, ", ")
	template := StyleVariant(strings.Replace(string(base), placeholder, arg, 1))

	hashed, names := generatedname.Hashable(arg)
	sum := sha256.Sum256([]byte(hashed))
	name := base.Name() + "-" + hex.EncodeToString(sum[:])[:8] + names

	paramVariants.Lock()
	paramVariants.byName[name] = template
	paramVariants.byTemplate[template] = paramVariant{name: name, base: base}
	paramVariants.Unlock()
	return template
}

// paramVariantByName returns the template registered under name.
func paramVariantByName(name string) (StyleVariant, bool) {
	paramVariants.RLock()
	defer paramVariants.RUnlock()
	v, ok := paramVariants.byName[name]
	return v, ok
}

// paramVariantOf returns the registration of a concrete template.
func paramVariantOf(v StyleVariant) (paramVariant, bool) {
	paramVariants.RLock()
	defer paramVariants.RUnlock()
	p, ok := paramVariants.byTemplate[v]
	return p, ok
}
