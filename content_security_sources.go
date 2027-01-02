package gomix

import (
	"slices"

	"github.com/raitucarp/gomix/element"
)

// PolicySourceList holds the places a directive of a ContentSecurityPolicy lets
// a page load from, or run, built from PolicySources():
//
//	PolicySources().Self().Host("https://images.example.com").Data()
type PolicySourceList struct {
	sources []string
}

// PolicySources starts an empty list of sources.
func PolicySources() *PolicySourceList {
	return &PolicySourceList{}
}

// add adds source, once.
func (sources *PolicySourceList) add(source string) *PolicySourceList {
	if !slices.Contains(sources.sources, source) {
		sources.sources = append(sources.sources, source)
	}
	return sources
}

// Self is the site's own origin: 'self'.
func (sources *PolicySourceList) Self() *PolicySourceList { return sources.add("'self'") }

// None allows nothing: 'none', which stands alone.
func (sources *PolicySourceList) None() *PolicySourceList { return sources.add("'none'") }

// Host is an origin or an address, such as https://cdn.example.com or
// https://*.example.com, or a scheme, such as wss:.
func (sources *PolicySourceList) Host(address string) *PolicySourceList { return sources.add(address) }

// Hash allows the inline script or style whose content hash is, as
// element.SHA384Integrity gives it, and, in browsers that support it, the
// external script with that integrity.
func (sources *PolicySourceList) Hash(hash element.IntegrityHash) *PolicySourceList {
	return sources.add("'" + string(hash) + "'")
}

// Data allows data: addresses, such as small pictures written inline.
func (sources *PolicySourceList) Data() *PolicySourceList { return sources.add("data:") }

// Blob allows blob: addresses, which scripts make from files in memory.
func (sources *PolicySourceList) Blob() *PolicySourceList { return sources.add("blob:") }

// HTTPS allows any address served over HTTPS.
func (sources *PolicySourceList) HTTPS() *PolicySourceList { return sources.add("https:") }

// UnsafeInline allows inline scripts or styles, and style attributes:
// what the policy is for, so prefer nonces, which gomix adds itself.
func (sources *PolicySourceList) UnsafeInline() *PolicySourceList {
	return sources.add("'unsafe-inline'")
}

// UnsafeEval allows scripts to run text as code, as Alpine.js does; gomix
// adds it to the scripts of an app that loads Alpine.
func (sources *PolicySourceList) UnsafeEval() *PolicySourceList { return sources.add("'unsafe-eval'") }

// WasmUnsafeEval allows WebAssembly to compile, and nothing else eval
// allows.
func (sources *PolicySourceList) WasmUnsafeEval() *PolicySourceList {
	return sources.add("'wasm-unsafe-eval'")
}

// StrictDynamic trusts the scripts a trusted script loads, and ignores
// the hosts listed beside it.
func (sources *PolicySourceList) StrictDynamic() *PolicySourceList {
	return sources.add("'strict-dynamic'")
}

// UnsafeHashes lets Hash allow event handler attributes, such as onclick.
func (sources *PolicySourceList) UnsafeHashes() *PolicySourceList {
	return sources.add("'unsafe-hashes'")
}

// ReportSample puts the start of a blocked script or style in reports.
func (sources *PolicySourceList) ReportSample() *PolicySourceList {
	return sources.add("'report-sample'")
}

// clone is a copy of the sources, which the policy can add to for one
// request.
func (sources *PolicySourceList) clone() *PolicySourceList {
	return &PolicySourceList{sources: slices.Clone(sources.sources)}
}
