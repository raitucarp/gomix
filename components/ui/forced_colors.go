package ui

import (
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/theme"
	"github.com/raitucarp/gomix/value"
)

// In forced-colours mode (Windows High Contrast) the browser replaces a
// page's colours with the reader's few system colours and drops every box
// shadow. A recipe that marks focus with a shadow, a selected item with a
// tint or a control with a filled background would then show none of
// them. So every recipe a page uses brings rules for that mode, in the
// accessibility layer after the recipes, which no recipe rule can
// override: focus draws an outline in the system's highlight colour,
// selected, checked, pressed and current parts take the highlight colours,
// controls get a visible edge and disabled parts the system's grey.
//
// A recipe adds what is particular to it, such as the filled part of a
// progress bar, with the styles.ForcedColors variant in its own styles.

// The states in which a part stands for the chosen one. A label is left
// out: it wraps a control that already shows the state.
const chosenStates = `:not(label):is([aria-selected=true],[aria-checked=true],[data-checked],[data-state=checked],[aria-pressed=true],[data-pressed],[aria-current]:not([aria-current=false]),[data-current],[data-highlighted])`

// The parts that are controls, whose edge would vanish with their
// background.
const controlParts = `:is(button,[role=button],[role=switch],[role=checkbox],[role=radio],[role=slider],[data-part=control],[data-part=track],[data-part=thumb])`

// The states in which a part cannot be used.
const disabledStates = `:is(:disabled,[data-disabled],[aria-disabled=true])`

// focusOutline is the ring every focused part draws in forced-colours mode.
func focusOutline() []styles.ApplyProp {
	return []styles.ApplyProp{
		styles.OutlineSolid(),
		OutlineWidth(2),
		styles.OutlineColor(value.SystemHighlight),
		styles.OutlineOffset(value.Px(2)),
	}
}

// forcedColorsRules returns the forced-colours rules of a recipe's parts,
// which every part of the recipe carries through its data-scope attribute.
func forcedColorsRules(t *theme.Theme, r *Recipe) []string {
	scope := "[" + scopeAttribute + `="` + r.name + `"]`
	var rules []string
	add := func(selector string, props ...styles.ApplyProp) {
		rules = append(rules, styles.Rules(t, selector, styles.ForcedColors(props...))...)
	}

	add(scope+controlParts,
		styles.OutlineSolid(), OutlineWidth(1), styles.OutlineColor(value.SystemButtonText), styles.OutlineOffset(value.Px(-1)),
	)
	add(scope+chosenStates,
		styles.ForcedColorAdjustNone(),
		styles.BgColor(value.SystemHighlight),
		styles.TextColor(value.SystemHighlightText),
		styles.BorderColor(value.SystemHighlight),
	)
	add(scope+disabledStates,
		styles.TextColor(value.SystemGrayText),
		styles.BorderColor(value.SystemGrayText),
		styles.OutlineColor(value.SystemGrayText),
	)
	add(scope+":focus-visible", focusOutline()...)
	add(scope+":has(> input:focus-visible)", focusOutline()...)
	return rules
}
