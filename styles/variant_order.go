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

// rankOfName returns the rank of the variant named name, as rankOf ranks
// it. A concrete parameterized variant ranks with its base, found with its
// name, so its name and template are looked up together.
func rankOfName(name string) int {
	if p, ok := paramVariantByName(name); ok {
		return rankOf(p.base)
	}
	return rankOf(VariantNameOfAttr(name))
}

// compareVariantNames orders variant names ("md", "dark:hover",
// "has-1a2b3c4d") so that a rule whose conditions apply more narrowly
// comes later, whatever order its variants were nested in. Like Tailwind
// CSS, it compares the ranks of each name's parts from the highest down:
// Md(First(...)) and First(Md(...)) both come after Sm(First(...)), and a
// chain follows its own highest part ("md:hover" right after "md"). Names
// with the same parts are ordered by their templates, so parameterized
// variants follow their arguments, not their hashes.
func compareVariantNames(a, b string) int {
	ranksA, ranksB := descendingRanks(a), descendingRanks(b)
	if c := slices.Compare(ranksA, ranksB); c != 0 {
		return c
	}
	if c := strings.Compare(templatesOf(a), templatesOf(b)); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

// descendingRanks returns the ranks of the parts of a variant name, highest
// first.
func descendingRanks(name string) []int {
	parts := strings.Split(name, ":")
	ranks := make([]int, len(parts))
	for i, part := range parts {
		ranks[i] = rankOfName(part)
	}
	slices.SortFunc(ranks, func(x, y int) int { return cmp.Compare(y, x) })
	return ranks
}

// templatesOf returns the templates of the parts of a variant name.
func templatesOf(name string) string {
	parts := strings.Split(name, ":")
	for i, part := range parts {
		parts[i] = string(VariantNameOfAttr(part))
	}
	return strings.Join(parts, ":")
}

// sortVariantNames sorts names in rule order.
func sortVariantNames(names []string) {
	slices.SortFunc(names, compareVariantNames)
}
