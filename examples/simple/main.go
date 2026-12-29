package main

//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias -include=addons/htmx,addons/modern-normalize,addons/google-fonts,icons/fontawesome-5,icons/ant-design-icons

const (
	homePath               = LocationPath("/")
	blogPath               = LocationPath("/blog")
	blogAboutPath          = LocationPath("/blog/about/{name}")
	shopPath               = LocationPath("/shop")
	blogArticleFramentPath = FragmentPath("/blog/{permalink}")
)

func main() {
	App(
		Name("Simple App"),
		Features(
			Logger(),
		),
		Web(
			Layout(
				AppLayout(),
			),
			WebAddons(
				HtmxAddon("2.0.7"),
				ModernNormalizeAddon(),
				UseGoogleFontPlaywriteDeGrund().Install(),
			),

			FragmentAt(blogArticleFramentPath,
				FragmentComponent(BlogArticleFragment),
			),

			StyleGlobal(CSS{
				"html": Style(
					BgSlate(900),
					Dark(
						BgSlate(200),
					),
				),
				"div": Style(
					Dark(
						TextRed(400),
						Hover(
							TextBlue(400),
						),
					),
				),
			}),

			// page
			PageAt(homePath,
				PageTitle("Home Page"),
				PageComponent(HomeLayout),

				PageAt(blogPath,
					PageTitle("The New Blog"),
					PageComponent(BlogHomePage),

					PageAt(blogAboutPath,
						PageTitle("Blog About"),
						PageComponent(BlogAboutPage),
					),
				),
			),
			PageAt(shopPath,
				PageTitle("Shop Page"),
				PageComponent(ShopLayout),
			),
		),
		Port(8080),
	)

}
