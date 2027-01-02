package element

import "golang.org/x/net/html"

type CrossOrigin string

const (
	CrossOriginAnonymous      CrossOrigin = "anonymous"
	CrossOriginUseCredentials CrossOrigin = "use-credentials"
)

type script struct {
	el *HtmlElement
}

func (s *script) InsideHead()           {}
func (s *script) Element() *HtmlElement { return s.el }
func (s *script) Render() string        { return s.el.Render() }

func (s *script) Async() *script {
	s.el.AddAttributeBool("async")
	return s
}

func (s *script) CrossOrigin(crossOrigin CrossOrigin) *script {
	s.el.AddAttribute("crossorigin", string(crossOrigin))
	return s
}

func (s *script) Defer() *script {
	s.el.AddAttributeBool("defer")
	return s
}

// Integrity sets the hashes the fetched script must match one of, or the
// browser refuses it: Integrity(SHA384Integrity(content)).
func (s *script) Integrity(hashes ...IntegrityHash) *script {
	s.el.AddAttribute("integrity", integrityList(hashes))
	return s
}

func (s *script) Src(url string) *script {
	s.el.AddAttribute("src", url)
	return s
}

// NoModule runs the script only in browsers that do not support modules.
func (s *script) NoModule() *script {
	s.el.AddAttributeBool("nomodule")
	return s
}

func (s *script) ReferrerPolicy(policy RefererPolicy) *script {
	s.el.AddAttribute("referrerpolicy", string(policy))
	return s
}

func (s *script) Content(content string) *script {
	s.el.node.FirstChild = &html.Node{
		Type: html.TextNode,
		Data: content,
	}
	return s
}

func Script() *script {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "script",
		},
	}

	a := &script{el: el}

	return a
}

// Blocking holds the page's rendering back until the script has run.
func (s *script) Blocking() *script {
	s.el.AddAttribute("blocking", "render")
	return s
}

// FetchPriority sets the priority of the script's fetch.
func (s *script) FetchPriority(priority FetchPriority) *script {
	s.el.AddAttribute("fetchpriority", string(priority))
	return s
}
