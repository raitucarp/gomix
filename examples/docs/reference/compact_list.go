package reference

import (
	"github.com/raitucarp/gomix/element"
	"sort"
	"strconv"
	"strings"
)

// compactList lists declarations that have no doc comment, one line each:
// the signature, its name in bold, linked to itself. A short list is one
// run. A long one, such as the thousands of utilities of the styles
// package, is grouped by the source file each comes from, which names
// what they are about, in alphabetical order; a file with too many is
// split by initial too. Each group folds away, and the browser opens it
// when a search of the page finds a name inside.
func compactList(items []ReferenceItem) *HtmlElement {
	if len(items) <= foldAfter {
		return compactLines(items)
	}
	files, byFile := groupBy(items, func(item ReferenceItem) string {
		return strings.ReplaceAll(strings.TrimSuffix(item.File, ".go"), "_", " ")
	})
	sort.Strings(files)
	var oversized []string
	for _, file := range files {
		if len(byFile[file]) > largestFileGroup {
			oversized = append(oversized, file)
		}
	}
	for _, file := range oversized {
		files, byFile = splitByInitial(files, byFile, file)
	}
	groups := Div().Element().Style(compactGroupsStyle...)
	for _, file := range files {
		groups.Children(Details(
			Summary(
				Span(Text(file)).Element().Style(compactFileStyle...),
				Span(Text(strconv.Itoa(len(byFile[file])))).Element().Style(compactCountStyle...),
			).Element().Style(compactSummaryStyle...),
			compactLines(byFile[file]),
		).Element().Style(compactGroupStyle...))
	}
	return groups
}

// foldAfter is the most declarations a compact list shows in one run.
const foldAfter = 40

// largestFileGroup is the most declarations one source file's group may
// hold; a file with more, such as the thousands of style props of the
// components package, is split by initial.
const largestFileGroup = 400

// splitByInitial replaces the group of a file with one group for each
// initial of its names, in alphabetical order: props A, props B, and so on.
func splitByInitial(keys []string, groups map[string][]ReferenceItem, file string) ([]string, map[string][]ReferenceItem) {
	initials, byInitial := groupBy(groups[file], func(item ReferenceItem) string { return strings.ToUpper(displayName(item)[:1]) })
	sort.Strings(initials)
	delete(groups, file)
	var replaced []string
	for _, key := range keys {
		if key != file {
			replaced = append(replaced, key)
			continue
		}
		for _, initial := range initials {
			name := file + " " + initial
			replaced = append(replaced, name)
			groups[name] = byInitial[initial]
		}
	}
	return replaced, groups
}

// groupBy sorts items into groups by key, keeping the order in which each
// key is first met.
func groupBy(items []ReferenceItem, key func(ReferenceItem) string) ([]string, map[string][]ReferenceItem) {
	var keys []string
	groups := map[string][]ReferenceItem{}
	for _, item := range items {
		name := key(item)
		if _, seen := groups[name]; !seen {
			keys = append(keys, name)
		}
		groups[name] = append(groups[name], item)
	}
	return keys, groups
}

// compactLines is one run of compact lines.
func compactLines(items []ReferenceItem) *HtmlElement {
	list := Ul().Element().Style(compactLinesStyle...)
	for _, item := range items {
		line := shortSignature(item)
		name := displayName(item)
		code := HtmlCode().Element()
		if rest, found := strings.CutPrefix(line, name); found {
			code.Children(A(Text(name)).Href("#"+anchor(item)).Element().Style(compactNameStyle...), Text(rest))
		} else {
			code.Children(Text(line))
		}
		list.Children(Li(code).Element().Id(element.ElementIdentifier(anchor(item))).Style(compactLineStyle...))
	}
	return list
}

var (
	compactGroupsStyle  = []ApplyProp{CssGrid(), Gap(1), Mt(3)}
	compactGroupStyle   = []ApplyProp{RoundedLg(), Border(), BorderColor(TokenEdgeFaint), Open(BgColor(TokenSurfaceSoft))}
	compactSummaryStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(3), Px(3), Py(2), CursorPointer(), ListNone(), Marker(Hidden()),
		RoundedLg(), Hover(BgColor(TokenSurfaceSoft)),
	}
	compactFileStyle  = []ApplyProp{Grow(), FontMono(), TextSm(), FontMedium(), TextColor(TokenInk)}
	compactCountStyle = []ApplyProp{TextXs(), TextColor(TokenInkFaint), TabularNums()}
	compactLinesStyle = []ApplyProp{ListNone(), M(0), Px(3), Py(2), CssGrid(), Gap(1)}
	compactLineStyle  = []ApplyProp{ScrollMt(24), FontMono(), TextSm(), Leading(6), TextColor(TokenInkSoft), WrapBreakWord()}
	compactNameStyle  = []ApplyProp{FontSemibold(), TextColor(TokenInk), NoUnderline(), Hover(TextColor(TokenPaletteInk))}
)
