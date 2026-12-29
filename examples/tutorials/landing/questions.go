package landing

// questions answers what visitors ask before they sign up, in an
// accordion that keeps one answer open at a time.
func questions() IsComponent {
	return Section(
		H2(Text("Questions")).Element().Style(headingStyle...),
		Div(
			Accordion(
				AccordionItem("trial",
					AccordionTrigger(Text("Is there a free trial of Pro?")),
					AccordionContent(Text("Yes: every account gets thirty days of Pro, with no card needed.")),
				),
				AccordionItem("cancel",
					AccordionTrigger(Text("Can I cancel at any time?")),
					AccordionContent(Text("Yes. Your lists stay yours, and you can export them whenever you like.")),
				),
				AccordionItem("platforms",
					AccordionTrigger(Text("Which devices does it run on?")),
					AccordionContent(Text("Any modern browser, on the desktop and on the phone.")),
				),
			).DefaultValue("trial").VariantEnclosed(),
		).Element().Style(questionsStyle...),
	).Element().Style(sectionStyle...)
}
