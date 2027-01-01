package chat

// Routes are the chat's web parameters: the browser side of the
// components (Use) and htmx, the support page, and the fragments htmx asks
// for. The fragments need a running server, so the chat has no static
// build.
func Routes() []AppParam {
	return []AppParam{
		TitleTemplate("{title} | Northwind"),
		WebAddons(Use(), HtmxAddon()),
		PageAt("/", PageTitle("Support"), PageComponent(supportPage)),
		FragmentAt(sendPath, FragmentComponent(sendFragment)),
		FragmentAt(AnswerRoute.FragmentPath(), FragmentComponent(answerFragment)),
	}
}
