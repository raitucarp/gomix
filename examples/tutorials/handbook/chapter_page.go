package handbook

// ChapterPage is a chapter: the sidebar beside its Markdown, rendered as
// gomix elements in the theme's prose style, with ids on its headings so
// they can be linked to, and the pager below.
func ChapterPage(chapter Chapter) IsComponent {
	article := Markdown(chapter.Source()).FlavourGitHub().HeadingIds().CodeBlocks(codeBlock)
	return Stack(
		Box(Sidebar(chapter)).Component().W(48).FlexNone(),
		Stack(Box(article).AsArticle(), Separator(), Pager(chapter)).Gap(8).Component().Grow().MinW(0),
	).DirectionRow().Gap(12).AlignStart()
}

// codeBlock shows a fenced block of code with its language's colours and
// a button that copies it.
func codeBlock(language string, source string) IsElement {
	return CodeBlock(source).Language(CodeBlockLanguage(language)).CopyButton().Element()
}
