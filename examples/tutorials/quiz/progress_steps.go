package quiz

import "strconv"

// progressSteps shows where the reader is in the quiz: a step for each
// question, the ones before the current one complete. The server writes
// the current step into the page, so it is right before any script runs.
func progressSteps(current int) IsComponent {
	items := make([]*StepsItemComponent, 0, len(questions))
	for index := range questions {
		items = append(items, StepsItem(StepsTitle(Text("Question "+strconv.Itoa(index+1)))))
	}
	return Steps(StepsList(items...)).DefaultStep(current).SizeSmall().PaletteTeal()
}
