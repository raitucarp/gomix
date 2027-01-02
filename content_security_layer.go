package gomix

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"golang.org/x/net/html"
)

// HeaderContentSecurityPolicy carries a page's ContentSecurityPolicy, and
// HeaderContentSecurityPolicyReportOnly one that only reports.
const (
	HeaderContentSecurityPolicy           HeaderName = "Content-Security-Policy"
	HeaderContentSecurityPolicyReportOnly HeaderName = "Content-Security-Policy-Report-Only"
	HeaderReportingEndpoints              HeaderName = "Reporting-Endpoints"
)

// alpineAddonName is the name the Alpine.js addon records on the app, as
// its AddonName says; Alpine runs text as code, so its scripts need
// 'unsafe-eval'.
const alpineAddonName = "Alpine.js Core"

// googleFontsStylesheets serve the stylesheets of Google Fonts, whose font
// files come from googleFontsFiles.
const (
	googleFontsStylesheets = "https://fonts.googleapis.com"
	googleFontsFiles       = "https://fonts.gstatic.com"
)

// ContentSecurity sends policy with every response the app serves, and
// gives every script, style and stylesheet gomix writes into a page or
// fragment that request's nonce, which the policy allows, so what gomix
// writes runs and a script slipped in does not. It tells htmx the nonce
// too, for the styles htmx adds itself.
//
//	App(ContentSecurity(NewContentSecurityPolicy()), Web(...))
func ContentSecurity(policy *ContentSecurityPolicy) AppParam {
	return func(app *Application) (Scope, func(params ...any)) {
		return AppScope, func(...any) {
			app.addLayer(layerSecurityPolicy, contentSecurityLayer(app, policy))
		}
	}
}

// contentSecurityLayer sends the policy with a fresh nonce each request,
// and gives the request's page that nonce.
func contentSecurityLayer(app *Application, policy *ContentSecurityPolicy) Middleware {
	var learning sync.Once
	var known *ContentSecurityPolicy
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			learning.Do(func() { known = policy.withWhatTheAppLoads(app) })
			nonce := newNonce()
			header := HeaderContentSecurityPolicy
			if known.reportOnly {
				header = HeaderContentSecurityPolicyReportOnly
			}
			writer.Header().Set(string(header), known.header(nonce))
			if known.reportTo != "" {
				writer.Header().Set(string(HeaderReportingEndpoints), reportingGroup+`="`+known.reportTo+`"`)
			}
			next.ServeHTTP(writer, withDocumentRewrite(request, func(root *html.Node) {
				addNonces(root, nonce)
			}))
		})
	}
}

// withWhatTheAppLoads is the policy with the hosts of the app's own
// scripts and stylesheets, and what its addons need, when it knows the
// app.
func (policy *ContentSecurityPolicy) withWhatTheAppLoads(app *Application) *ContentSecurityPolicy {
	known := policy.clone()
	if !policy.knowsApp {
		return known
	}
	for _, loaded := range app.web.scripts {
		if origin := originOf(loaded.data); loaded.kind == scriptUrl && origin != "" {
			known.ScriptSource(PolicySources().Host(origin))
		}
	}
	for _, stylesheet := range app.web.stylesheets {
		if origin := originOf(stylesheet); origin != "" {
			known.StyleSource(PolicySources().Host(origin))
			if origin == googleFontsStylesheets {
				known.FontSource(PolicySources().Host(googleFontsFiles))
			}
		}
	}
	if app.IsAddonActivated(alpineAddonName) {
		known.ScriptSource(PolicySources().UnsafeEval())
	}
	return known
}

// originOf is the origin of an absolute address, such as
// https://cdn.example.com, or "" for one of the site's own.
func originOf(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return ""
	}
	scheme := parsed.Scheme
	if scheme == "" {
		scheme = "https"
	}
	return scheme + "://" + parsed.Host
}

// newNonce is 16 random bytes, written for a header: a new one each
// request, so a nonce seen once is worth nothing.
func newNonce() string {
	random := make([]byte, 16)
	rand.Read(random)
	return base64.RawStdEncoding.EncodeToString(random)
}

// addNonces gives every script, style and stylesheet under root nonce,
// and tells htmx, through the page's htmx-config, to give the styles it
// adds the nonce too.
func addNonces(root *html.Node, nonce string) {
	for node := range root.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		switch node.Data {
		case "script", "style":
			setNodeAttribute(node, "nonce", nonce)
		case "link":
			if relation, _ := nodeValue(node, "rel"); strings.Contains(relation, "stylesheet") {
				setNodeAttribute(node, "nonce", nonce)
			}
		case "head":
			tellHtmxTheNonce(node, nonce)
		}
	}
}

// htmxConfigurationName names the meta element htmx reads its settings
// from.
const htmxConfigurationName = "htmx-config"

// tellHtmxTheNonce sets htmx's inlineStyleNonce and inlineScriptNonce in
// head's htmx-config, adding one or keeping what a page set there.
func tellHtmxTheNonce(head *html.Node, nonce string) {
	var meta *html.Node
	for child := head.FirstChild; child != nil; child = child.NextSibling {
		if name, _ := nodeValue(child, "name"); child.Type == html.ElementNode && child.Data == "meta" && name == htmxConfigurationName {
			meta = child
		}
	}
	settings := map[string]any{}
	if meta == nil {
		meta = &html.Node{Type: html.ElementNode, Data: "meta", Attr: []html.Attribute{{Key: "name", Val: htmxConfigurationName}}}
		head.InsertBefore(meta, head.FirstChild)
	} else if written, found := nodeValue(meta, "content"); found && json.Unmarshal([]byte(written), &settings) != nil {
		return
	}
	settings["inlineStyleNonce"] = nonce
	settings["inlineScriptNonce"] = nonce
	encoded, _ := json.Marshal(settings)
	setNodeAttribute(meta, "content", string(encoded))
}
