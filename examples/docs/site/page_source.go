package site

import (
	"slices"
	"strings"
)

// pageSource is the header's Code button and the drawer it opens: the Go
// files that make the current page, each in a tab. The files are long, so
// the drawer holds a line of text in their place, and htmx loads them from
// the page's codeAddress the first time the drawer opens. A page whose
// file the generator did not record, such as a generated gallery page,
// gets an empty span in its place.
func pageSource(sourceFile string) IsComponent {
	if _, found := pageSourceFiles[sourceFile]; !found {
		return Span()
	}
	loading := P(Translation(SiteMessages.LoadingTheCode())).Element().Style(pageSourceLoadingStyle...)
	Htmx(loading).Get(codeAddress(sourceFile)).TriggerWith(HtmxOn(HtmxIntersect).Once()).SwapOuterHTML()
	trigger := DrawerTrigger(Icon(LuCodeXml()).FromStylesheet(), Span(Translation(SiteMessages.Code())).Element().Style(pageSourceLabelStyle...))
	trigger.Element().AriaLabelTranslation(SiteMessages.ShowThePageCode())
	trigger.Element().Style(pageSourceTriggerStyle...)
	return Drawer("page-source",
		trigger,
		DrawerBackdrop(),
		DrawerContent(
			DrawerHeader(
				DrawerTitle(Translation(SiteMessages.ThePageCode())),
				DrawerDescription(Translation(SiteMessages.ThePageFiles(sourceFile))),
			),
			DrawerBody(loading),
			DrawerCloseTrigger(),
		),
	).PlacementEnd().SizeXl()
}

// codeAddress is where the static site holds the files of a page's source
// file: site/landing.go has its files at /code/site/landing/.
func codeAddress(sourceFile string) string {
	return "/code/" + strings.TrimSuffix(sourceFile, ".go") + "/"
}

// pageCode is the fragment htmx loads into a page's Code drawer: one file,
// or each of the files in a tab.
func pageCode(sourceFile string) IsComponent {
	files := pageSourceFiles[sourceFile]
	if len(files) == 1 {
		return CodeFile(files[0], sourceFiles[files[0]])
	}
	var triggers []*TabsTriggerComponent
	var panels []*TabsContentComponent
	for _, file := range files {
		value := tabValue(file)
		triggers = append(triggers, TabsTrigger(value, Text(fileName(file))))
		panels = append(panels, TabsContent(value, CodeFile(file, sourceFiles[file])))
	}
	return Tabs(TabsList(triggers...), panels...).Id("page-source-files").VariantLine().SizeSm()
}

// pageFragments are the parts of pages that htmx loads later: the search's
// list and each page's code.
func pageFragments(pages []DocumentationPage) []AppParam {
	fragments := []AppParam{
		FragmentAt(searchListAddress, FragmentLanguages(LanguageEnglish), FragmentComponent(func(*Fragment) IsComponent { return searchList(pages) })),
	}
	sourceFiles := make([]string, 0, len(pageSourceFiles))
	for sourceFile := range pageSourceFiles {
		sourceFiles = append(sourceFiles, sourceFile)
	}
	slices.Sort(sourceFiles)
	for _, sourceFile := range sourceFiles {
		fragments = append(fragments, FragmentAt(FragmentPath(codeAddress(sourceFile)), FragmentLanguages(LanguageEnglish), FragmentComponent(func(*Fragment) IsComponent { return pageCode(sourceFile) })))
	}
	return fragments
}

// fileName is a file's name without its package: "math.go".
func fileName(file string) string {
	return file[strings.LastIndex(file, "/")+1:]
}

// tabValue turns a file into a tab's value: "addon/math.go" becomes
// "addon-math-go".
func tabValue(file string) string {
	return strings.NewReplacer("/", "-", ".", "-", "_", "-").Replace(file)
}

var (
	pageSourceTriggerStyle = []ApplyProp{
		CssFlex(), ItemsCenter(), Gap(1.5), H(9), Px(2.5), RoundedMd(), TextSm(), FontMedium(), TextColor(TokenInkSoft),
		Hover(BgColor(TokenSurfaceTint), TextColor(TokenInk)),
	}
	pageSourceLabelStyle   = []ApplyProp{Hidden(), Md(Inline()), Xl(Hidden()), TwoXl(Inline())}
	pageSourceLoadingStyle = []ApplyProp{TextSm(), TextColor(TokenInkSoft)}
)
