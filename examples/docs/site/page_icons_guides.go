package site

// guidePageIcons draw the pages of Start, Guides, Tutorials and Templates
// in the sidebar, and the first page of the sections that list things.
var guidePageIcons = map[LocationPath]func() IsComponent{
	// Start.
	"/start/":            func() IsComponent { return LuRocket() },
	"/start/quick-start": func() IsComponent { return LuZap() },
	"/start/aliases":     func() IsComponent { return LuAtSign() },
	"/start/credits":     func() IsComponent { return LuHeartHandshake() },
	// Guides.
	"/guides/":                      func() IsComponent { return LuCompass() },
	"/guides/palettes":              func() IsComponent { return LuPalette() },
	"/guides/recipes":               func() IsComponent { return LuChefHat() },
	"/guides/theming":               func() IsComponent { return LuSwatchBook() },
	"/guides/aliases-and-shortcuts": func() IsComponent { return LuKeyboard() },
	"/guides/static-generation":     func() IsComponent { return LuServer() },
	"/guides/typed-routes":          func() IsComponent { return LuSignpost() },
	"/guides/control-flow":          func() IsComponent { return LuSplit() },
	"/guides/search-engines":        func() IsComponent { return LuGlobe() },
	"/guides/translations":          func() IsComponent { return LuLanguages() },
	"/guides/rest-api":              func() IsComponent { return LuServer() },
	"/guides/websockets":            func() IsComponent { return LuCable() },
	"/guides/server-sent-events":    func() IsComponent { return LuRadioTower() },
	"/guides/sessions":              func() IsComponent { return LuKeyRound() },
	"/guides/forms-and-uploads":     func() IsComponent { return LuListChecks() },
	"/guides/security-and-speed":    func() IsComponent { return LuShieldCheck() },
	"/guides/production":            func() IsComponent { return LuServerCog() },
	"/guides/background-jobs":       func() IsComponent { return LuCalendarClock() },
	"/guides/modules":               func() IsComponent { return LuBlocks() },
	"/guides/your-own-component":    func() IsComponent { return LuPuzzle() },
	"/guides/icons":                 func() IsComponent { return LuShapes() },
	"/guides/fonts":                 func() IsComponent { return LuTypeOutline() },
	"/guides/interactivity":         func() IsComponent { return LuMountainSnow() },
	"/guides/htmx":                  func() IsComponent { return LuArrowLeftRight() },
	// Tutorials.
	"/tutorials/":          func() IsComponent { return LuGraduationCap() },
	"/tutorials/blog":      func() IsComponent { return LuNotebookPen() },
	"/tutorials/dashboard": func() IsComponent { return LuLayoutDashboard() },
	"/tutorials/landing":   func() IsComponent { return LuPlaneLanding() },
	"/tutorials/theming":   func() IsComponent { return LuPaintRoller() },
	// Templates.
	"/templates/":          func() IsComponent { return LuLayoutTemplate() },
	"/templates/sign-in":   func() IsComponent { return LuLogIn() },
	"/templates/pricing":   func() IsComponent { return LuBadgeDollarSign() },
	"/templates/dashboard": func() IsComponent { return LuLayoutDashboard() },
	"/templates/settings":  func() IsComponent { return LuSettings() },
	// The first pages of the sections that list things.
	"/components/": func() IsComponent { return LuLayoutGrid() },
	"/icons/":      func() IsComponent { return LuShapes() },
	"/addons/":     func() IsComponent { return LuPuzzle() },
	"/reference/":  func() IsComponent { return LuLibrary() },
}
