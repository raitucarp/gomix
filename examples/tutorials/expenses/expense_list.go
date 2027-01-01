package expenses

// expenseList lists the month's expenses, the latest first, each with its
// day, category and amount.
func expenseList(expenses []Expense) IsComponent {
	if len(expenses) == 0 {
		return EmptyState(
			EmptyStateTitle(Text("Nothing spent this month")),
			EmptyStateDescription(Text("Record an expense and it shows here.")),
		)
	}
	items := make([]*DataListItemComponent, len(expenses))
	for index, expense := range expenses {
		items[index] = DataListItem(
			DataListItemLabel(
				Stack(
					Text(expense.Description),
					StyledText(Text(expense.Spent.Format("Monday 2 January"))).ToneMuted().SizeSmall(),
				).Gap(1),
			),
			DataListItemValue(
				Stack(Badge(Text(string(expense.Category))).PaletteTeal(), Text(expense.Amount.String())).
					DirectionRow().Gap(3).AlignCenter().JustifyEnd(),
			),
		)
	}
	return Card(CardBody(DataList(items...).OrientationHorizontal().Divided()))
}
