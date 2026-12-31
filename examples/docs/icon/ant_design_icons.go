package icon

func init() {
	RegisterSet(IconSetPage{
		Directory: "ant-design-icons",
		Title:     "Ant Design Icons",
		Package:   "ai",
		Prefix:    "Ai",
		Summary:   "The icons of the Ant Design system in three themes: outlined (AiOutline…), filled (AiFill…) and two-tone (AiTwotone…), on a 1024-unit grid.",
		Upstream:  "Ant Design Icons",
		Address:   "https://github.com/ant-design/ant-design-icons",
		Version:   "default branch (4.x)",
		Licence:   "MIT",
		Attribution: []string{
			"MIT: keep the licence text with copies of the files; no visible credit is required.",
		},
		Example: antDesignIconsExample,
	})
}

func antDesignIconsExample() IsComponent {
	return Div(
		AiOutlineHome().Element().Style(W(6), H(6)),
		AiOutlineSearch().Element().Style(W(6), H(6)),
		AiOutlineSetting().Element().Style(W(6), H(6)),
		AiFillHeart().Element().Style(W(8), H(8), TextColor(TokenInkError)),
	).Element().Style(CssFlex(), ItemsCenter(), Gap(4))
}
