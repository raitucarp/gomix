package site

// sectionIcon is the icon that stands for a section on a card whose page
// has no picture.
func sectionIcon(section SiteSection) IsComponent {
	switch section {
	case GettingStarted:
		return LuRocket()
	case Guides:
		return LuCompass()
	case Tutorials:
		return LuBookOpen()
	case Elements:
		return LuCodeXml()
	case Styles:
		return LuPaintbrush()
	case Components:
		return LuBlocks()
	case Templates:
		return LuLayoutTemplate()
	case Icons:
		return LuShapes()
	case Addons:
		return LuPuzzle()
	case Reference:
		return LuFileCode()
	}
	return LuFileCode()
}

// sectionBlend is the blend of hues a section's art is painted with: the
// site's own sky, teal and mint, or, for a few sections, the warm sunset or
// the green forest. None has violet in it.
func sectionBlend(section SiteSection) MotionBlend {
	switch section {
	case Tutorials, Styles:
		return MotionBlendSunset
	case Icons, Elements:
		return MotionBlendForest
	}
	return MotionBlendLagoon
}
