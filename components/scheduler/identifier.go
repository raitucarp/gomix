package scheduler

// defaultIdentifier identifies a scheduler until Identifier names it.
const defaultIdentifier = "scheduler"

// Identifier sets the scheduler's id, from which the ids of its parts are
// made; "scheduler" unless set. Give each scheduler of a page its own.
func (scheduler *RootComponent) Identifier(identifier string) *RootComponent {
	scheduler.identifier = identifier
	scheduler.update()
	return scheduler
}

// headingIdentifier is the id of the heading that names the view shown.
func (scheduler *RootComponent) headingIdentifier() string {
	return scheduler.identifier + "-heading"
}
