package component

import "github.com/raitucarp/gomix/element"

func init() {
	Register(ComponentPage{
		Name:        "Accordion",
		Summary:     "A stack of headings that each show or hide a section of content.",
		AlsoKnownAs: []string{"Disclosure group", "Exclusive accordion (Open UI)"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicAccordion),
			Demonstrate("Variants", accordionVariants),
			Demonstrate("Sizes", accordionSizes),
			Demonstrate("Several open at once", multipleAccordion),
			Demonstrate("Disabled item", disabledAccordionItem),
		},
		Parts: []AnatomyPart{
			Anatomy("Accordion", "div", "Holds the items, and which of them are open."),
			Anatomy("AccordionItem", "details", "One heading and its section."),
			Anatomy("AccordionTrigger", "summary", "The heading; opens and closes the item, followed by a chevron."),
			Anatomy("AccordionContent", "div", "The section shown when the item is open."),
		},
		Keyboard: []KeyBinding{
			Keystroke("Enter, Space", "Opens or closes the focused item."),
			Keystroke("Arrow Down, Arrow Up", "Moves focus to the next or previous heading."),
			Keystroke("Home, End", "Moves focus to the first or last heading."),
			Keystroke("Tab", "Moves focus out of the accordion."),
		},
		Accessibility: []string{
			"Items are native details elements, so their headings are announced as expandable and keep working without JavaScript.",
			"The items of an exclusive accordion share a name: the browser closes the open item when another opens.",
			"The name and the ids that link each heading to its section come from the item values; give accordions that share their values their own ID, or they close each other's items.",
		},
	})
}

func basicAccordion() IsComponent {
	return Accordion(
		AccordionItem("shipping",
			AccordionTrigger(Text("Shipping")),
			AccordionContent(Text("Orders ship within two working days.")),
		),
		AccordionItem("returns",
			AccordionTrigger(Text("Returns")),
			AccordionContent(Text("Return any item within 30 days.")),
		),
	).Id("basic-accordion").DefaultValue("shipping")
}

func accordionVariants() IsComponent {
	return Stack(
		ShippingAccordion("accordion-variant-outline").VariantOutline(),
		ShippingAccordion("accordion-variant-subtle").VariantSubtle(),
		ShippingAccordion("accordion-variant-enclosed").VariantEnclosed(),
		ShippingAccordion("accordion-variant-plain").VariantPlain(),
	).Gap(8)
}

func accordionSizes() IsComponent {
	return Stack(
		ShippingAccordion("accordion-size-small").SizeSmall(),
		ShippingAccordion("accordion-size-medium").SizeMedium(),
		ShippingAccordion("accordion-size-large").SizeLarge(),
	).Gap(8)
}

func multipleAccordion() IsComponent {
	return ShippingAccordion("multiple-accordion").Multiple().DefaultValue("shipping", "returns")
}

func disabledAccordionItem() IsComponent {
	return Accordion(
		AccordionItem("shipping",
			AccordionTrigger(Text("Shipping")),
			AccordionContent(Text("Orders ship within two working days.")),
		),
		AccordionItem("gift-wrap",
			AccordionTrigger(Text("Gift wrapping (unavailable)")),
			AccordionContent(Text("Not offered at the moment.")),
		).Disabled(),
	).Id("disabled-item-accordion")
}

// ShippingAccordion is the accordion the examples above restyle.
func ShippingAccordion(id string) *AccordionRootComponent {
	return Accordion(
		AccordionItem("shipping", AccordionTrigger(Text("Shipping")), AccordionContent(Text("Two working days."))),
		AccordionItem("returns", AccordionTrigger(Text("Returns")), AccordionContent(Text("Within 30 days."))),
	).Id(element.ElementIdentifier(element.ElementIdentifier(id)))
}
