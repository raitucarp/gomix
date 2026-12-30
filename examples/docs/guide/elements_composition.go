package guide

func elementsInCard() IsComponent {
	return Card(
		CardHeader(CardTitle(Text("Season ticket"))),
		CardBody(
			P(Text("Unlimited crossings for a year. "), Badge(Text("Most chosen"))),
			Ul(Li(Text("Priority boarding")), Li(Text("A free bicycle space"))).Element().Style(ListDisc(), Pl(5)),
		),
		CardFooter(Button(Text("Buy for 480 euros"))),
	).Element().Style(MaxWSm())
}

func renderedHtml() IsComponent {
	link := A(Text("Utility classes")).Href("/guides/styling").Element().Class("next-guide").Title("The next guide")
	return Div(
		link,
		CodeListing(link.Render()),
	).Element().Style(CssFlex(), FlexCol(), Gap(3))
}
