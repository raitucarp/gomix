package drawer

import (
	"github.com/raitucarp/gomix/components/internal/behavior"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// Dock is the narrowest screen on which a docked drawer stays in place in
// the page instead of opening over it.
type Dock string

const (
	// DockSm docks the drawer on screens 40rem wide and wider.
	DockSm Dock = "sm"
	// DockMd docks the drawer on screens 48rem wide and wider.
	DockMd Dock = "md"
	// DockLg docks the drawer on screens 64rem wide and wider.
	DockLg Dock = "lg"
	// DockXl docks the drawer on screens 80rem wide and wider.
	DockXl Dock = "xl"
	// Dock2xl docks the drawer on screens 96rem wide and wider.
	Dock2xl Dock = "2xl"
)

// keyDock is the recipe key of the dock, data-dock.
const keyDock ui.VariantKey = "dock"

// Dock keeps the drawer in place in the page on screens at least dock
// wide, as a site's navigation sits beside its pages: there its body lays
// out as part of the page, and its triggers, header, footer and close
// trigger hide. On narrower screens it opens over the page, as a popover
// rather than a modal window, since what it holds is navigation the
// reader may leave by tabbing on. A page then holds its navigation once
// for every screen, rather than once beside the page and again in a menu.
//
// Place the drawer where its body belongs on wide screens, and open it
// from elsewhere, such as a site's bar, with a trigger that Opens it.
func (drawer *RootComponent) Dock(dock Dock) *RootComponent {
	recipe.Set(drawer.element, keyDock, string(dock))
	if drawer.content != nil && drawer.dock == "" {
		drawer.content.becomePopover(drawer.backdrop)
	}
	drawer.dock = dock
	drawer.wire()
	return drawer
}

// becomePopover puts the panel in a popover in place of the dialog
// element, keeping the positioner's place, part and backdrop.
func (content *ContentComponent) becomePopover(backdrop bool) {
	popover := element.Div().Element().Popover()
	recipe.Part(popover, partPositioner)
	if backdrop {
		popover.AddAttributeBool("data-backdrop")
	}
	dialog, panel := content.element.GetNode(), content.panel.GetNode()
	dialog.RemoveChild(panel)
	popover.GetNode().AppendChild(panel)
	if parent := dialog.Parent; parent != nil {
		parent.InsertBefore(popover.GetNode(), dialog)
		parent.RemoveChild(dialog)
	}
	content.element = popover
}

// commands are the invoker commands that open and close the drawer: a
// modal window's, or a docked drawer's popover's.
func (drawer *RootComponent) commands() (open, close behavior.InvokerCommand) {
	if drawer.dock != "" {
		return behavior.CommandTogglePopover, behavior.CommandHidePopover
	}
	return behavior.CommandShowModal, behavior.CommandClose
}
