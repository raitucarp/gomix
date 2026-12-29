package icon

// GalleryIcon is one icon of a gallery: the name of its function in its
// own package, and the function.
type GalleryIcon struct {
	Name string
	Icon func() IconsIsIcon
}

// iconList is every icon of one set, as icongenerator found them, and how
// many bytes of markup the set's SVG files make on a page.
type iconList struct {
	icons       []GalleryIcon
	markupBytes int
}

// iconLists holds the icons of each set, by its directory under icons/.
var iconLists = map[string]iconList{}

// registerIcons records the icons of the set in directory. The generated
// files call it while initialising package variables, before the init
// functions of the set pages run.
func registerIcons(directory string, markupBytes int, icons []GalleryIcon) bool {
	iconLists[directory] = iconList{icons: icons, markupBytes: markupBytes}
	return true
}
