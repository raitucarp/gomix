package dashboard

// helpTopics answers common questions in an accordion, one open at a time.
func helpTopics() IsComponent {
	return Accordion(
		AccordionItem("refunds",
			AccordionTrigger(Text("How do refunds work?")),
			AccordionContent(Text("Refunds go back to the original payment method within five working days.")),
		),
		AccordionItem("exports",
			AccordionTrigger(Text("Can I export orders?")),
			AccordionContent(Text("Every table can be downloaded as a CSV file from its menu.")),
		),
		AccordionItem("roles",
			AccordionTrigger(Text("What can each role do?")),
			AccordionContent(Text("Viewers read, editors change orders, administrators also manage the team.")),
		),
	).VariantSubtle().SizeSmall()
}
