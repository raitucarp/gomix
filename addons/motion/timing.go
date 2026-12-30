package motion

// Delay waits before the entrance plays.
func (effects *Effects) Delay(milliseconds int) *Effects {
	return effects.milliseconds(delayAttribute, milliseconds)
}

// Duration sets how long the entrance plays; 700 milliseconds unless set.
func (effects *Effects) Duration(milliseconds int) *Effects {
	return effects.milliseconds(durationAttribute, milliseconds)
}

// Stagger plays the entrance on each child instead of the element itself,
// one after another, the given time apart: a list or grid that fills in.
func (effects *Effects) Stagger(milliseconds int) *Effects {
	return effects.milliseconds(staggerAttribute, milliseconds)
}

// Repeat plays the entrance each time the element scrolls into view, not
// only the first time.
func (effects *Effects) Repeat() *Effects {
	effects.element.AddAttributeBool(repeatAttribute)
	return effects
}
