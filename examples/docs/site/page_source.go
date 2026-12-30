package site

import "strings"

// pageSource is the header's Code button and the drawer it opens: the Go
// files that make the current page, each in a tab. A page whose file the
// generator did not record, such as a generated gallery page, gets an
// empty span in its place.
func pageSource(sourceFile string) IsComponent {
	files, found := pageSourceFiles[sourceFile]
	if !found {
		return Span()
	}
	var body IsComponent
	if len(files) == 1 {
		body = CodeFile(files[0], sourceFiles[files[0]])
	} else {
		var triggers []*TabsTriggerComponent
		var panels []*TabsContentComponent
		for _, file := range files {
			value := tabValue(file)
			triggers = append(triggers, TabsTrigger(value, Text(fileName(file))))
			panels = append(panels, TabsContent(value, CodeFile(file, sourceFiles[file])))
		}
		body = Tabs(TabsList(triggers...), panels...).ID("page-source-files").VariantLine().SizeSm()
	}
	trigger := DrawerTrigger(Icon(LuCodeXml()), Span(Text("Code")).Element().Style(pageSourceLabelStyle...))
	trigger.Element().Aria("label", "Show the Go code of this page")
	trigger.Element().Style(pageSourceTriggerStyle...)
	return Drawer("page-source",
		trigger,
		DrawerBackdrop(),
		DrawerContent(
			DrawerHeader(
				DrawerTitle(Text("The Go code of this page")),
				DrawerDescription(Text("Every page of this site is written with gomix. These are the files that make this one: "+sourceFile+" and what it uses.")),
			),
			DrawerBody(body),
			DrawerCloseTrigger(),
		),
	).PlacementEnd().SizeXl()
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
	pageSourceLabelStyle = []ApplyProp{Hidden(), Md(Inline()), Xl(Hidden()), TwoXl(Inline())}
)
