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
	}
	return LuFileCode()
}

// sectionBlend is the blend of hues a section's art is painted with.
func sectionBlend(section SiteSection) MotionBlend {
	switch section {
	case Guides, Reference:
		return MotionBlendOcean
	case Tutorials, Styles:
		return MotionBlendSunset
	case Components, Templates:
		return MotionBlendBerry
	case Icons, Elements:
		return MotionBlendForest
	}
	return MotionBlendGo
}
