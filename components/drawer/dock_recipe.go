package drawer

import (
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/styles"
)

// dockVariant is the look of a drawer docked from a breakpoint: at and
// above it, from, the positioner, panel and body give their boxes up, so
// what the body holds lays out in the page, and the parts that only serve
// a drawer that opens hide.
func dockVariant(dock Dock, from func(...styles.ApplyProp) styles.ApplyProp) ui.RecipeOption {
	return ui.RecipeVariant(keyDock, string(dock),
		ui.PartStyle(partPositioner, from(styles.Contents())),
		ui.PartStyle(partContent, from(styles.Contents())),
		ui.PartStyle(partBody, from(styles.Contents())),
		ui.PartStyle(partTrigger, from(styles.Hidden())),
		ui.PartStyle(partHeader, from(styles.Hidden())),
		ui.PartStyle(partFooter, from(styles.Hidden())),
		ui.PartStyle(partCloseTrigger, from(styles.Hidden())),
	)
}
