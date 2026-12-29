package styles

import (
	"cmp"
	"slices"
	"strings"
)

// variantOrder is the order rules are written in, so that later rules win
// over earlier ones of equal specificity, mobile-first:
//
//   - the base rule
//   - selector variants (states, structure, pseudo-elements, attributes)
//   - preference media queries (dark, motion, contrast, pointer, ...)
//   - max-* breakpoints, widest first
//   - breakpoints, narrowest first
//   - container queries: max-* widest first, then min narrowest first
//   - print, @supports and @starting-style
var variantOrder = []StyleVariant{
	defaultVar,

	// selectors
	first, last, only, odd, even, firstOfType, lastOfType, onlyOfType,
	nth, nthLast, nthOfType, nthLastOfType, empty,
	directChildren, allDescendants, notLastChild, has, group, peer, in, not, is, inert,
	visited, target, open,
	def, checked, indeterminate, optional, required, valid, invalid,
	userValid, userInvalid, inRange, outOfRange, placeholderShown,
	detailsContent, autofill, readOnly, enabled, disabled,
	ariaBusy, ariaChecked, ariaDisabled, ariaExpanded, ariaHidden,
	ariaPressed, ariaReadonly, ariaRequired, ariaSelected, aria, data,
	rtl, ltr,
	focusWithin, hover, focus, focusVisible, active,
	before, after, firstLetter, firstLine, marker, selection, file,
	backdrop, placeholder,

	// preference media queries
	motionSafe, motionReduce, contrastMore, contrastLess, forcedColors,
	invertedColors, pointerFine, pointerCoarse, pointerNone,
	anyPointerFine, anyPointerCoarse, anyPointerNone, portrait, landscape,
	noscript, dark,

	// breakpoints
	max, max2xl, maxXl, maxLg, maxMd, maxSm,
	sm, md, lg, xl, _2xl, min,

	// container queries
	containerMax, containerMax7xl, containerMax6xl, containerMax5xl,
	containerMax4xl, containerMax3xl, containerMax2xl, containerMaxXl,
	containerMaxLg, containerMaxMd, containerMaxSm, containerMaxXs,
	containerMax2xs, containerMax3xs,
	container3xs, container2xs, containerXs, containerSm, containerMd,
	containerLg, containerXl, container2xl, container3xl, container4xl,
	container5xl, container6xl, container7xl, containerMin,

	print, supports, starting,
}

var variantRank = func() map[StyleVariant]int {
	rank := make(map[StyleVariant]int, len(variantOrder))
	for i, v := range variantOrder {
		rank[v] = i
	}
	return rank
}()

// rankOf returns the position of a variant in variantOrder; a concrete
// parameterized variant ranks with its base. Unknown variants go last.
func rankOf(v StyleVariant) int {
	if p, ok := paramVariantOf(v); ok {
		v = p.base
	}
	if r, ok := variantRank[v]; ok {
		return r
	}
	return len(variantOrder)
}

// compareVariantNames orders variant names ("md", "dark:hover",
// "has-1a2b3c4d") by the ranks of their parts, then by name, so that a
// chain follows its first part ("md:hover" right after "md").
func compareVariantNames(a, b string) int {
	pa, pb := strings.Split(a, ":"), strings.Split(b, ":")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if c := cmp.Compare(rankOf(VariantNameOfAttr(pa[i])), rankOf(VariantNameOfAttr(pb[i]))); c != 0 {
			return c
		}
	}
	if c := cmp.Compare(len(pa), len(pb)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

// sortVariantNames sorts names in rule order.
func sortVariantNames(names []string) {
	slices.SortFunc(names, compareVariantNames)
}
