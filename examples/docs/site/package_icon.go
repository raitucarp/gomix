package site

import "strings"

// addonIcons draw each addon, by the name of its directory under addons/
// and the slug of its page where the two differ (chart and charts).
var addonIcons = map[string]func() IsComponent{
	"alpinejs":         func() IsComponent { return LuMountainSnow() },
	"htmx":             func() IsComponent { return LuArrowLeftRight() },
	"hyperscript":      func() IsComponent { return LuSquareTerminal() },
	"google-fonts":     func() IsComponent { return LuTypeOutline() },
	"modern-normalize": func() IsComponent { return LuEraser() },
	"math":             func() IsComponent { return LuSigma() },
	"chart":            func() IsComponent { return LuChartLine() },
	"charts":           func() IsComponent { return LuChartLine() },
	"three":            func() IsComponent { return LuRotate3D() },
	"diagram":          func() IsComponent { return LuWorkflow() },
	"diagrams":         func() IsComponent { return LuWorkflow() },
	"markdown":         func() IsComponent { return LuFileText() },
	"highlight":        func() IsComponent { return LuHighlighter() },
	"motion":           func() IsComponent { return LuWandSparkles() },
	"router":           func() IsComponent { return LuRoute() },
	"state":            func() IsComponent { return LuToggleRight() },
	"socialcard":       func() IsComponent { return LuImage() },
	"analytics":        func() IsComponent { return LuChartPie() },
	"geomap":           func() IsComponent { return LuMap() },
	"maps":             func() IsComponent { return LuMap() },
	"geomap/messages":  func() IsComponent { return LuMap() },
}

// coreIcons draw the packages everything else is built on, by their path
// in the repository; "" is the gomix package itself.
var coreIcons = map[string]func() IsComponent{
	"":                           func() IsComponent { return LuPackage() },
	"components":                 func() IsComponent { return LuBlocks() },
	"constants":                  func() IsComponent { return LuVariable() },
	"design":                     func() IsComponent { return LuDraftingCompass() },
	"schema":                     func() IsComponent { return LuBraces() },
	"i18n":                       func() IsComponent { return LuLanguages() },
	"openapi":                    func() IsComponent { return LuFileJson() },
	"element":                    func() IsComponent { return LuCodeXml() },
	"icons":                      func() IsComponent { return LuShapes() },
	"styles":                     func() IsComponent { return LuPaintbrush() },
	"theme":                      func() IsComponent { return LuPalette() },
	"theme/presets/highcontrast": func() IsComponent { return LuContrast() },
	"theme/presets/openprops":    func() IsComponent { return LuPaintBucket() },
	"validation":                 func() IsComponent { return LuShieldCheck() },
	"value":                      func() IsComponent { return LuRuler() },
}

// componentPackageIcons draw the packages under components/ that are not
// a component of the catalogue.
var componentPackageIcons = map[string]func() IsComponent{
	"flash_alerts": func() IsComponent { return LuBellRing() },
	"hstack":       func() IsComponent { return LuColumns2() },
	"live_chart":   func() IsComponent { return LuChartSpline() },
	"vstack":       func() IsComponent { return LuRows2() },
	"ui":           func() IsComponent { return LuLayoutTemplate() },
	"utility":      func() IsComponent { return LuWrench() },
}

// AddonIcon is the icon of an addon, by its directory under addons/ or the
// slug of its page.
func AddonIcon(name string) func() IsComponent {
	return addonIcons[name]
}

// PackageIcon is the icon of a gomix package, by its path in the
// repository: a component package has its component's icon, an addon its
// addon's, and a core package its own. It is nil for a package without
// one.
func PackageIcon(path string) func() IsComponent {
	if name, found := strings.CutPrefix(path, "components/"); found {
		if icon, found := componentPackageIcons[name]; found {
			return icon
		}
		for component, icon := range componentIcons {
			if strings.EqualFold(strings.ReplaceAll(name, "_", ""), component) {
				return icon
			}
		}
		return nil
	}
	if name, found := strings.CutPrefix(path, "addons/"); found {
		return addonIcons[name]
	}
	return coreIcons[path]
}
