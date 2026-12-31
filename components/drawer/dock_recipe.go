package drawer

// dockVariant is the look of a drawer docked from a breakpoint: at and
// above it, from, the positioner, panel and body give their boxes up, so
// what the body holds lays out in the page, and the parts that only serve
// a drawer that opens hide.
func dockVariant(dock Dock, from func(...ApplyProp) ApplyProp) RecipeOption {
	return RecipeVariant(keyDock, string(dock),
		PartStyle(partPositioner, from(Contents())),
		PartStyle(partContent, from(Contents())),
		PartStyle(partBody, from(Contents())),
		PartStyle(partTrigger, from(Hidden())),
		PartStyle(partHeader, from(Hidden())),
		PartStyle(partFooter, from(Hidden())),
		PartStyle(partCloseTrigger, from(Hidden())),
	)
}
