package handbook

// SampleSidebar is the sidebar while the configuration is read.
func SampleSidebar() IsComponent {
	return Sidebar(chapters[2])
}

// SampleChapter is the install chapter's Markdown and its pager.
func SampleChapter() IsComponent {
	return Stack(Markdown(chapters[1].Source()).FlavourGitHub().HeadingIds().CodeBlocks(codeBlock), Pager(chapters[1])).Gap(6)
}
