package gomix

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// csrfLayer checks each request that changes something and is sent as a
// form, gives every request's pages their tokens, and sets the visitor's
// cookie when a page handed out a token the browser cannot check yet.
func csrfLayer(app *Application, settings *csrfSettings) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			visitor := newCSRFVisitor(request, settings.cookie.Name())
			if csrfChecks(request) && !settings.exempts(app, request) && !visitor.accepts(csrfTokenSent(writer, request)) {
				Forbidden("This form has expired or came from another site: reload the page and send it again.").ServeHTTP(writer, request)
				return
			}
			request = request.WithContext(context.WithValue(request.Context(), csrfKey{}, visitor))
			request = withDocumentRewrite(request, func(root *html.Node) {
				addCSRFTokens(root, visitor)
			})
			hooked := hookResponse(writer, func() {
				if visitor.needsCookie() {
					cookie := settings.cookie.Clone()
					if request.TLS != nil {
						cookie.Secure()
					}
					cookie.Value(visitor.cookieValue()).Write(writer)
				}
			})
			next.ServeHTTP(hooked, request)
			if response, isHooked := hooked.(*hookedResponse); isHooked {
				response.finish()
			}
		})
	}
}

// csrfChecks is whether request needs a token: it changes something, and
// another site's page could have sent it, as a form or as text, without
// the browser asking the server first.
func csrfChecks(request *http.Request) bool {
	switch Method(request.Method) {
	case MethodGet, MethodHead, MethodOptions, MethodTrace:
		return false
	}
	if request.Header.Get(string(HeaderCSRFToken)) != "" {
		return true
	}
	switch requestMediaType(request) {
	case MediaTypeForm, MediaTypeMultipartForm, MediaTypePlainText, "":
		return true
	}
	return false
}

// exempts is whether request goes to a route that opted out of the check.
func (settings *csrfSettings) exempts(app *Application, request *http.Request) bool {
	settings.building.Do(func() {
		settings.exemptRoutes = http.NewServeMux()
		languages := app.siteLanguages()
		taken := map[string]bool{}
		for _, path := range append(append([]LocationPath{}, settings.exempt...), app.csrfExempt...) {
			for _, language := range languages {
				pattern, _ := standardPattern(LocationPath(languagePath(language, languages, string(path))))
				if !taken[pattern] {
					taken[pattern] = true
					settings.exemptRoutes.Handle(pattern, http.NotFoundHandler())
				}
			}
		}
	})
	_, pattern := settings.exemptRoutes.Handler(request)
	return pattern != ""
}

// htmxHeaders is the attribute of the headers htmx sends with the
// requests of an element alone, and inheritedHtmxHeaders of an element
// and of every element inside it.
const (
	htmxHeaders          = "hx-headers"
	inheritedHtmxHeaders = "hx-headers:inherited"
)

// addCSRFTokens gives every form under root that posts a hidden field
// with a token, and tells htmx, on a page's body, to send one with every
// request.
func addCSRFTokens(root *html.Node, visitor *csrfVisitor) {
	token := ""
	tokenOnce := func() string {
		if token == "" {
			token = visitor.token()
		}
		return token
	}
	for node := range root.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		switch node.Data {
		case "form":
			method, _ := nodeValue(node, "method")
			if strings.EqualFold(method, string(MethodPost)) && !holdsCSRFField(node) {
				node.InsertBefore(csrfField(tokenOnce()), node.FirstChild)
			}
		case "body":
			addCSRFHeader(node, tokenOnce)
		}
	}
}

// addCSRFHeader tells htmx, on a page's body, to send the token with
// every request, in one hx-headers:inherited holding the headers the body
// gave htmx already. A body's headers are the page's, so headers written
// without :inherited join them, and the body is left with one attribute
// of headers. Headers that are not JSON are left as they are, without the
// token.
func addCSRFHeader(body *html.Node, token func() string) {
	headers := map[string]string{}
	for _, name := range []string{htmxHeaders, inheritedHtmxHeaders} {
		if written, found := nodeValue(body, name); found {
			if json.Unmarshal([]byte(written), &headers) != nil {
				return
			}
		}
	}
	headers[string(HeaderCSRFToken)] = token()
	encoded, _ := json.Marshal(headers)
	removeNodeAttribute(body, htmxHeaders)
	setNodeAttribute(body, inheritedHtmxHeaders, string(encoded))
}

// holdsCSRFField is whether form has a token field already, written by
// hand.
func holdsCSRFField(form *html.Node) bool {
	for node := range form.Descendants() {
		if name, _ := nodeValue(node, "name"); node.Type == html.ElementNode && node.Data == "input" && name == CSRFTokenField {
			return true
		}
	}
	return false
}

// csrfField is the hidden field that carries token.
func csrfField(token string) *html.Node {
	return &html.Node{Type: html.ElementNode, Data: "input", DataAtom: atom.Input, Attr: []html.Attribute{
		{Key: "type", Val: "hidden"},
		{Key: "name", Val: CSRFTokenField},
		{Key: "value", Val: token},
	}}
}

// nodeValue is the value of node's attribute key, and whether it has one.
func nodeValue(node *html.Node, key string) (string, bool) {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val, true
		}
	}
	return "", false
}
