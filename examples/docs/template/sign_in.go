package template

func init() {
	RegisterTemplate(TemplatePage{
		Slug:    "sign-in",
		Order:   1,
		Title:   "Sign in",
		Summary: "A centred card with an email and password form, a remember-me switch and a way to sign up.",
		Render:  SignInTemplate,
		Notes: []string{
			"Center and Container place the card in the middle of the screen at every width.",
			"Field ties each label, input and helper text together, so screen readers announce them as one.",
			"The form posts to /sign-in; point Action at your own handler.",
		},
	})
}

// SignInTemplate is a sign-in page.
func SignInTemplate() IsComponent {
	return Center(
		Container(
			Card(
				CardHeader(
					Heading(Text("Welcome back")).SizeExtraLarge(),
					CardDescription(Text("Sign in to pick up where you left off.")),
				),
				CardBody(
					Stack(
						Field(
							FieldLabel(Text("Email")),
							Input().TypeEmail().Name("email").AutoComplete("email").Placeholder("you@example.com").Required(),
						),
						Field(
							FieldLabel(Text("Password")),
							PasswordInput().Name("password").AutoComplete("current-password").Required(),
							FieldHelperText(Link(Text("Forgot your password?")).Href("#reset")),
						),
						Switch(Text("Keep me signed in")).Name("remember"),
						Button(Text("Sign in")).TypeSubmit().VariantSolid().SizeLarge(),
						Separator().Label(Text("or")),
						Button(Icon(LuGithub()), Text("Continue with GitHub")).VariantOutline().SizeLarge(),
					).Gap(5),
				),
				CardFooter(
					StyledText(Text("New here? "), Link(Text("Create an account")).Href("#sign-up")).ToneMuted().SizeSmall(),
				),
			).VariantElevated().SizeLarge(),
		).SizeSmall(),
	).Component().MinHScreen().Px(4).Py(12)
}
