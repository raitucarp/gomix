package element

import "golang.org/x/net/html"

type audio struct {
	el *HtmlElement
}

func (a *audio) Autoplay() *audio {
	a.el.AddAttributeBool("autoplay")
	return a
}

func (a *audio) Controls() *audio {
	a.el.AddAttributeBool("controls")
	return a
}

func (a *audio) Loop() *audio {
	a.el.AddAttributeBool("loop")
	return a
}

func (a *audio) Muted() *audio {
	a.el.AddAttributeBool("muted")
	return a
}

type AudioPreload string

const (
	AudioPreloadAuto     AudioPreload = "auto"
	AudioPreloadMetadata AudioPreload = "metadata"
	AudioPreloadNone     AudioPreload = "none"
)

func (a *audio) Preload(preload AudioPreload) *audio {
	a.el.AddAttribute("preload", string(preload))
	return a
}

func (a *audio) Src(url string) *audio {
	a.el.AddAttribute("src", url)
	return a
}

func (a *audio) Children(children ...IsElement) *audio {
	a.el.Children(children...)
	return a
}
func (a *audio) Component()            {}
func (a *audio) isHtml()               {}
func (a *audio) Element() *HtmlElement { return a.el }
func (a *audio) Render() string        { return a.el.Render() }

func Audio(child ...IsElement) *audio {
	el := &HtmlElement{
		node: &html.Node{
			Type: html.ElementNode,
			Data: "audio",
		},
	}

	el.Children(child...)
	a := &audio{el: el}
	return a
}

// CrossOrigin sets whether the media is fetched with credentials when it
// comes from another origin.
func (a *audio) CrossOrigin(crossOrigin CrossOrigin) *audio {
	a.el.AddAttribute("crossorigin", string(crossOrigin))
	return a
}
