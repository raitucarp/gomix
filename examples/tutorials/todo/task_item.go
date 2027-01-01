package todo

import "github.com/raitucarp/gomix/element"

// TaskItem is one task: a checkbox with its title, and a button that
// deletes it. Both send a request about the task to its address, and the
// answer replaces the task's own element, which its Anchor names.
//
// The checkbox sends PATCH when it changes, with its own value
// (IncludeThis): done=on when ticked, nothing when not. The delete button
// sends DELETE after the browser asks to confirm; the answer holds no
// task, so the task's element is swapped for nothing.
func TaskItem(task Task) IsComponent {
	checkbox := Checkbox(taskTitle(task)).Name(doneField)
	if task.Done {
		checkbox = checkbox.Checked()
	}
	remove := IconButton("Delete "+task.Title, LuTrash2()).VariantGhost().PaletteRed()
	return Card(
		CardBody(
			Stack(
				Htmx(checkbox).Patch(task.Address()).Trigger(HtmxChange).IncludeThis().
					Target(selectorOf(task.Anchor())).Swap(HtmxSwapOuterHTML),
				Htmx(remove).Delete(task.Address()).Confirm("Delete “"+task.Title+"”?").
					Target(selectorOf(task.Anchor())).Swap(HtmxSwapOuterHTML),
			).DirectionRow().JustifyBetween().AlignCenter().Gap(3),
		),
	).SizeSmall().Component().Id(element.ElementIdentifier(task.Anchor()))
}

// taskTitle is the title, faded once the task is done. It sits inside the
// checkbox's label, so it is a span (AsSpan), not a paragraph.
func taskTitle(task Task) IsComponent {
	if task.Done {
		return StyledText(Text(task.Title)).ToneMuted().AsSpan()
	}
	return Text(task.Title)
}
