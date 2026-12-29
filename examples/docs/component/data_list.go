package component

func init() {
	Register(ComponentPage{
		Name:        "DataList",
		Summary:     "A list of labelled values, such as the details of an order or a profile.",
		AlsoKnownAs: []string{"Description list", "Key-value list", "Definition list"},
		Examples: []Demonstration{
			Demonstrate("Basic", basicDataList),
			Demonstrate("Horizontal", horizontalDataList),
			Demonstrate("Sizes", dataListSizes),
			Demonstrate("Variants", dataListVariants),
			Demonstrate("Divided", dividedDataList),
			Demonstrate("Several values", dataListWithSeveralValues),
		},
		Parts: []AnatomyPart{
			Anatomy("DataList", "dl", "The list."),
			Anatomy("DataListItem", "div", "One label and its values."),
			Anatomy("DataListItemLabel", "dt", "What the value is."),
			Anatomy("DataListItemValue", "dd", "The value."),
		},
		Accessibility: []string{
			"A data list is a native description list, so screen readers announce it as a list and pair each label with its value.",
		},
	})
}

func basicDataList() IsComponent {
	return DataList(
		DataListItem(DataListItemLabel(Text("Name")), DataListItemValue(Text("Ada Lovelace"))),
		DataListItem(DataListItemLabel(Text("Email")), DataListItemValue(Text("ada@example.com"))),
		DataListItem(DataListItemLabel(Text("Role")), DataListItemValue(Text("Engineer"))),
	)
}

func horizontalDataList() IsComponent {
	return orderDetails().OrientationHorizontal()
}

func dataListSizes() IsComponent {
	return Div(
		orderDetails().SizeSmall(),
		orderDetails().SizeMedium(),
		orderDetails().SizeLarge(),
	).Element().Style(CssGrid(), GridCols(3), Gap(8))
}

func dataListVariants() IsComponent {
	return Div(
		orderDetails().VariantSubtle(),
		orderDetails().VariantBold(),
	).Element().Style(CssGrid(), GridCols(2), Gap(8))
}

func dividedDataList() IsComponent {
	return orderDetails().OrientationHorizontal().Divided().Component().MaxW(96)
}

func dataListWithSeveralValues() IsComponent {
	return DataList(
		DataListItem(DataListItemLabel(Text("Authors")),
			DataListItemValue(Text("Ada Lovelace")),
			DataListItemValue(Text("Charles Babbage")),
		),
		DataListItem(DataListItemLabel(Text("Published")), DataListItemValue(Text("1843"))),
	).OrientationHorizontal()
}

// orderDetails is the data list the examples share.
func orderDetails() *DataListRootComponent {
	return DataList(
		DataListItem(DataListItemLabel(Text("Order")), DataListItemValue(Text("#1042"))),
		DataListItem(DataListItemLabel(Text("Status")), DataListItemValue(Badge(Text("Shipped")).PaletteGreen())),
		DataListItem(DataListItemLabel(Text("Total")), DataListItemValue(Text("$42.00"))),
	)
}
