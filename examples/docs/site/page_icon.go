package site

// pageIconMaps are the icons of the pages that do not set their own, by
// the path of the page.
var pageIconMaps = []map[LocationPath]func() IsComponent{guidePageIcons, elementPageIcons, stylePageIcons}

// pageIcon is the icon a page is drawn with when it sets none, or nil.
func pageIcon(path LocationPath) func() IsComponent {
	for _, icons := range pageIconMaps {
		if icon, found := icons[path]; found {
			return icon
		}
	}
	return nil
}
