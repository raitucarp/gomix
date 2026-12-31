package analytics

import (
	"strings"

	"github.com/raitucarp/gomix/element"
)

// UmamiProvider counts visits with Umami, made with Umami.
type UmamiProvider struct {
	script        string
	website       string
	hostAddress   string
	domains       []string
	tagName       string
	excludeSearch bool
	excludeHash   bool
	afterConsent  bool
}

// Umami counts visits with Umami, a cookieless service you may host
// yourself: script is the address of its tracker, such as
// https://cloud.umami.is/script.js, and website the identifier of the
// site in Umami.
//
// Umami keeps no cookie, so it loads without asking unless AfterConsent
// says otherwise. It counts page views by itself, as the router moves
// between pages too.
func Umami(script string, website string) *UmamiProvider {
	return &UmamiProvider{script: script, website: website}
}

// HostAddress sends to another address than the script's, such as a
// proxy on the site's own domain.
func (umami *UmamiProvider) HostAddress(address string) *UmamiProvider {
	umami.hostAddress = address
	return umami
}

// Domains counts visits only on these host names, such as the published
// site and not a preview of it.
func (umami *UmamiProvider) Domains(domains ...string) *UmamiProvider {
	umami.domains = append(umami.domains, domains...)
	return umami
}

// Tag marks every visit with a tag, to compare variants of a site, such
// as two versions of a landing page.
func (umami *UmamiProvider) Tag(name string) *UmamiProvider {
	umami.tagName = name
	return umami
}

// ExcludeSearch counts pages without their query, so /search?q=boats and
// /search?q=trains are one page.
func (umami *UmamiProvider) ExcludeSearch() *UmamiProvider {
	umami.excludeSearch = true
	return umami
}

// ExcludeHash counts pages without their #fragment.
func (umami *UmamiProvider) ExcludeHash() *UmamiProvider {
	umami.excludeHash = true
	return umami
}

// AfterConsent waits for the visitor to allow it in the consent banner,
// for sites that read the European rules strictly.
func (umami *UmamiProvider) AfterConsent() *UmamiProvider {
	umami.afterConsent = true
	return umami
}

func (umami *UmamiProvider) applyTo(chosen *configuration) {
	chosen.providers = append(chosen.providers, umami)
}

// The attributes Umami's script reads, by their names there.
const (
	umamiWebsiteAttribute       = "data-website-id"
	umamiHostAddressAttribute   = "data-host-url"
	umamiDomainsAttribute       = "data-domains"
	umamiTagAttribute           = "data-tag"
	umamiExcludeSearchAttribute = "data-exclude-search"
	umamiExcludeHashAttribute   = "data-exclude-hash"
	umamiTrue                   = "true"
)

// tag writes Umami's own attributes beside analytics.js's, which copies
// them onto the script it loads.
func (umami *UmamiProvider) tag() *element.HtmlElement {
	tag := inertTag(kindUmami, umami.script, nil, umami.afterConsent)
	tag.AddAttribute(umamiWebsiteAttribute, umami.website)
	if umami.hostAddress != "" {
		tag.AddAttribute(umamiHostAddressAttribute, umami.hostAddress)
	}
	if len(umami.domains) > 0 {
		tag.AddAttribute(umamiDomainsAttribute, strings.Join(umami.domains, ","))
	}
	if umami.tagName != "" {
		tag.AddAttribute(umamiTagAttribute, umami.tagName)
	}
	if umami.excludeSearch {
		tag.AddAttribute(umamiExcludeSearchAttribute, umamiTrue)
	}
	if umami.excludeHash {
		tag.AddAttribute(umamiExcludeHashAttribute, umamiTrue)
	}
	return tag
}
