package bleed

import "github.com/raitucarp/gomix/styles"

// Each option pulls the bleed past one or two edges of its container by a
// number of spacing units: match the container's padding to reach its
// border. Inline edges follow the text direction.

// Inline reaches past both sides.
func (bleed *RootComponent) Inline(units int) *RootComponent {
	bleed.element.Style(styles.Mx(-units))
	return bleed
}

// Block reaches past the top and the bottom.
func (bleed *RootComponent) Block(units int) *RootComponent {
	bleed.element.Style(styles.My(-units))
	return bleed
}

// InlineStart reaches past the side where lines start.
func (bleed *RootComponent) InlineStart(units int) *RootComponent {
	bleed.element.Style(styles.Ms(-units))
	return bleed
}

// InlineEnd reaches past the side where lines end.
func (bleed *RootComponent) InlineEnd(units int) *RootComponent {
	bleed.element.Style(styles.Me(-units))
	return bleed
}

// BlockStart reaches past the top.
func (bleed *RootComponent) BlockStart(units int) *RootComponent {
	bleed.element.Style(styles.Mt(-units))
	return bleed
}

// BlockEnd reaches past the bottom.
func (bleed *RootComponent) BlockEnd(units int) *RootComponent {
	bleed.element.Style(styles.Mb(-units))
	return bleed
}
