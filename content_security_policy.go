package gomix

import (
	"slices"
	"strings"
)

// policyDirective names a directive of a Content-Security-Policy.
type policyDirective string

const (
	directiveDefault         policyDirective = "default-src"
	directiveScript          policyDirective = "script-src"
	directiveScriptAttribute policyDirective = "script-src-attr"
	directiveStyle           policyDirective = "style-src"
	directiveStyleAttribute  policyDirective = "style-src-attr"
	directiveImage           policyDirective = "img-src"
	directiveFont            policyDirective = "font-src"
	directiveConnect         policyDirective = "connect-src"
	directiveMedia           policyDirective = "media-src"
	directiveObject          policyDirective = "object-src"
	directiveFrame           policyDirective = "frame-src"
	directiveWorker          policyDirective = "worker-src"
	directiveManifest        policyDirective = "manifest-src"
	directiveFrameAncestors  policyDirective = "frame-ancestors"
	directiveFormAction      policyDirective = "form-action"
	directiveBaseAddress     policyDirective = "base-uri"
)

// SecurityPolicy is a Content-Security-Policy: it tells browsers where a
// page may load scripts, styles, pictures and the rest from, so a script
// someone slipped into the page does not run. Build one with
// NewContentSecurityPolicy, which knows what gomix writes, and give it to
// ContentSecurity:
//
//	ContentSecurity(NewContentSecurityPolicy().
//		ImageSource(PolicySources().Host("https://images.example.com")).
//		ReportTo("/csp-reports"))
//
// Each directive method adds sources to its directive.
type SecurityPolicy struct {
	directives      map[policyDirective]*PolicySourceList
	upgradeInsecure bool
	reportOnly      bool
	reportTo        string
	// knowsApp adds what the app loads, such as its CDN scripts.
	knowsApp bool
}

// NewContentSecurityPolicy is a policy that allows the site's own files
// and what gomix writes, and nothing else: default-src, script-src and
// style-src 'self', with a nonce each request for the scripts and styles
// gomix writes into the page; the hosts of the app's own Scripts and
// Stylesheets; 'unsafe-eval' when the app loads Alpine.js, which needs
// it; pictures from the site or data: addresses; no plugins; and forms
// and the base address kept to the site.
func NewContentSecurityPolicy() *SecurityPolicy {
	policy := EmptyContentSecurityPolicy()
	policy.knowsApp = true
	return policy.
		DefaultSource(PolicySources().Self()).
		ScriptSource(PolicySources().Self()).
		StyleSource(PolicySources().Self()).
		ImageSource(PolicySources().Self().Data()).
		FontSource(PolicySources().Self()).
		ConnectSource(PolicySources().Self()).
		ObjectSource(PolicySources().None()).
		BaseAddress(PolicySources().Self()).
		FormAction(PolicySources().Self()).
		FrameAncestors(PolicySources().Self())
}

// EmptyContentSecurityPolicy is a policy with no directive, to write from
// scratch. Scripts and styles still get a nonce each request.
func EmptyContentSecurityPolicy() *SecurityPolicy {
	return &SecurityPolicy{directives: map[policyDirective]*PolicySourceList{}}
}

// directive adds sources to name.
func (policy *SecurityPolicy) directive(name policyDirective, sources *PolicySourceList) *SecurityPolicy {
	kept := policy.directives[name]
	if kept == nil {
		kept = PolicySources()
		policy.directives[name] = kept
	}
	for _, source := range sources.sources {
		kept.add(source)
	}
	return policy
}

// DefaultSource is where anything the other directives leave out may
// come from.
func (policy *SecurityPolicy) DefaultSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveDefault, sources)
}

// ScriptSource is where scripts may come from.
func (policy *SecurityPolicy) ScriptSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveScript, sources)
}

// ScriptSourceAttribute is what event handler attributes, such as
// onclick, may run.
func (policy *SecurityPolicy) ScriptSourceAttribute(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveScriptAttribute, sources)
}

// StyleSource is where stylesheets and style elements may come from.
func (policy *SecurityPolicy) StyleSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveStyle, sources)
}

// StyleSourceAttribute is what style attributes may hold.
func (policy *SecurityPolicy) StyleSourceAttribute(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveStyleAttribute, sources)
}

// ImageSource is where pictures and icons may come from.
func (policy *SecurityPolicy) ImageSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveImage, sources)
}

// FontSource is where fonts may come from.
func (policy *SecurityPolicy) FontSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveFont, sources)
}

// ConnectSource is what scripts may connect to: fetch, web sockets and
// event streams.
func (policy *SecurityPolicy) ConnectSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveConnect, sources)
}

// MediaSource is where audio and video may come from.
func (policy *SecurityPolicy) MediaSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveMedia, sources)
}

// ObjectSource is where plugins, object and embed, may come from.
func (policy *SecurityPolicy) ObjectSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveObject, sources)
}

// FrameSource is what the page may show in frames.
func (policy *SecurityPolicy) FrameSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveFrame, sources)
}

// WorkerSource is where workers may come from.
func (policy *SecurityPolicy) WorkerSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveWorker, sources)
}

// ManifestSource is where the web app manifest may come from.
func (policy *SecurityPolicy) ManifestSource(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveManifest, sources)
}

// FrameAncestors is which sites may show the page in a frame: Self keeps
// other sites from framing it.
func (policy *SecurityPolicy) FrameAncestors(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveFrameAncestors, sources)
}

// FormAction is where the page's forms may send.
func (policy *SecurityPolicy) FormAction(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveFormAction, sources)
}

// BaseAddress is what a base element may set the page's base address to.
func (policy *SecurityPolicy) BaseAddress(sources *PolicySourceList) *SecurityPolicy {
	return policy.directive(directiveBaseAddress, sources)
}

// UpgradeInsecureRequests asks browsers to load the page's http: addresses
// over HTTPS.
func (policy *SecurityPolicy) UpgradeInsecureRequests() *SecurityPolicy {
	policy.upgradeInsecure = true
	return policy
}

// ReportOnly reports what the policy would block without blocking it, to
// try a policy out first.
func (policy *SecurityPolicy) ReportOnly() *SecurityPolicy {
	policy.reportOnly = true
	return policy
}

// ReportTo sends browsers' reports of what the policy blocked to address.
func (policy *SecurityPolicy) ReportTo(address string) *SecurityPolicy {
	policy.reportTo = address
	return policy
}

// directiveOrder writes the directives in a steady order, the most
// general first.
var directiveOrder = []policyDirective{
	directiveDefault, directiveScript, directiveScriptAttribute, directiveStyle, directiveStyleAttribute,
	directiveImage, directiveFont, directiveConnect, directiveMedia, directiveObject, directiveFrame,
	directiveWorker, directiveManifest, directiveFrameAncestors, directiveFormAction, directiveBaseAddress,
}

// reportingGroup names the endpoint the policy's reports go to.
const reportingGroup = "gomix-csp"

// clone is a copy of the policy, which the app's own sources are added to.
func (policy *SecurityPolicy) clone() *SecurityPolicy {
	copied := *policy
	copied.directives = make(map[policyDirective]*PolicySourceList, len(policy.directives))
	for name, sources := range policy.directives {
		copied.directives[name] = sources.clone()
	}
	return &copied
}

// header writes the policy as its header holds it, with nonce, when
// given, allowing the scripts and styles that carry it.
func (policy *SecurityPolicy) header(nonce string) string {
	var written []string
	for _, name := range directiveOrder {
		sources, found := policy.directives[name]
		if !found {
			continue
		}
		list := slices.Clone(sources.sources)
		if nonce != "" && (name == directiveScript || name == directiveStyle) {
			list = append(list, "'nonce-"+nonce+"'")
		}
		if len(list) > 1 {
			list = slices.DeleteFunc(list, func(source string) bool { return source == "'none'" })
		}
		written = append(written, string(name)+" "+strings.Join(list, " "))
	}
	if policy.upgradeInsecure {
		written = append(written, "upgrade-insecure-requests")
	}
	if policy.reportTo != "" {
		written = append(written, "report-uri "+policy.reportTo, "report-to "+reportingGroup)
	}
	return strings.Join(written, "; ")
}

// String writes the policy without a nonce.
func (policy *SecurityPolicy) String() string {
	return policy.header("")
}
