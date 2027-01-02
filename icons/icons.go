package icons

import (
	"embed"
	"path"
	"sync"

	"github.com/raitucarp/gomix/element"
	"golang.org/x/net/html"
)

type IsIcon interface {
	IsIcon()
	Element() *element.HtmlElement
	Name() string
}

func readSvgIcon(fs embed.FS, svgPaths ...string) (string, error) {
	f, err := fs.ReadFile(path.Join(svgPaths...) + ".svg")
	if err != nil {
		return "", err
	}

	return string(f), err
}

// CreateSvgElementByFs returns the svg element of the icon file at paths
// in fs, as a copy of its own to change. Each icon is read, parsed and
// recoloured once: a page may draw the same icon many times, and every
// page of a site draws the icons of its navigation.
func CreateSvgElementByFs(fs embed.FS, paths ...string) *element.HtmlElement {
	file := iconFile{files: fs, path: path.Join(paths...)}
	if prepared, found := preparedIcons.Load(file); found {
		return element.CreateElementByNode(copyNode(prepared.(*html.Node)))
	}
	f, err := readSvgIcon(fs, paths...)
	if err != nil {
		panic(err)
	}
	svgEl, _ := element.SvgString(f)
	icon := svgEl.Element()
	inlineStylesheet(icon.GetNode())
	drawInCurrentColor(icon)
	preparedIcons.Store(file, icon.GetNode())
	return element.CreateElementByNode(copyNode(icon.GetNode()))
}

// iconFile names an icon file: the files it is in and its path there.
type iconFile struct {
	files embed.FS
	path  string
}

// preparedIcons are the svg nodes of the icons read so far, as
// CreateSvgElementByFs makes them, by file; each caller gets a copy.
var preparedIcons sync.Map
