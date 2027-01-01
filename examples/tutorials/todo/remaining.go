package todo

import "strconv"

// Remaining counts the tasks left, beside the button that clears the done
// ones. Every answer carries it out of band, so the count stays right
// whatever changed.
func Remaining(left int) IsComponent {
	clear := Button(LuCheckCheck(), Text("Clear done tasks")).VariantOutline().SizeSmall()
	return Stack(
		StyledText(Text(tasksLeft(left))).ToneMuted(),
		Htmx(clear).Delete(string(clearPath)).Target(selectorOf(taskListAnchor)).Swap(HtmxSwapOuterHTML),
	).DirectionRow().JustifyBetween().AlignCenter().Component().Id(remainingAnchor)
}

// tasksLeft says how many tasks are left, in words.
func tasksLeft(left int) string {
	switch left {
	case 0:
		return "Nothing left to do."
	case 1:
		return "1 task left"
	}
	return strconv.Itoa(left) + " tasks left"
}

// remainingOutOfBand is the count, marked to replace the one on the page.
func remainingOutOfBand() IsComponent {
	return Htmx(Remaining(tasks.Left())).SwapOutOfBand()
}
