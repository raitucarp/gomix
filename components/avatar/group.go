package avatar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"strconv"
)

// GroupComponent is a row of overlapping avatars.
type GroupComponent struct {
	element  *element.HtmlElement
	avatars  []*RootComponent
	size     Size
	stacking Stacking
	maximum  int
	built    bool
}

// Group renders avatars in an overlapping row. The group's options apply
// when it is first rendered.
func Group(avatars ...*RootComponent) *GroupComponent {
	group := &GroupComponent{element: element.Div().Element(), avatars: avatars, size: SizeMd, stacking: StackingLastOnTop}
	groupRecipe.Part(group.element, ui.RootPart)
	group.element.Role("group")
	return group
}

// Max shows at most count avatars, followed by one that says how many
// more there are, such as "+3".
func (group *GroupComponent) Max(count int) *GroupComponent {
	group.maximum = count
	return group
}

// Size sets the size of every avatar in the group.
func (group *GroupComponent) Size(size Size) *GroupComponent {
	group.size = size
	groupRecipe.Set(group.element, ui.KeySize, string(size))
	return group
}

// Stacking sets which avatar is drawn on top where they overlap.
func (group *GroupComponent) Stacking(stacking Stacking) *GroupComponent {
	group.stacking = stacking
	return group
}

// Element returns the group's element, holding its avatars.
func (group *GroupComponent) Element() *element.HtmlElement {
	if !group.built {
		group.built = true
		group.build()
	}
	return group.element
}

// Component returns the group for utility styles.
func (group *GroupComponent) Component() *components.Comp {
	return &components.Comp{El: group.Element()}
}

// build adds the avatars to the group, sized and stacked, followed by the
// "+n" avatar when Max hides some.
func (group *GroupComponent) build() {
	shown := group.avatars
	if group.maximum > 0 && group.maximum < len(shown) {
		shown = shown[:group.maximum]
	}
	members := append([]*RootComponent{}, shown...)
	if hidden := len(group.avatars) - len(shown); hidden > 0 {
		members = append(members, moreAvatar(hidden))
	}
	for index, avatar := range members {
		avatar.Size(group.size)
		if group.stacking == StackingFirstOnTop {
			avatar.element.Style(styles.Z(len(members) - index))
		}
		group.element.Children(avatar.element)
	}
}

// moreAvatar is the avatar that stands for count hidden ones.
func moreAvatar(count int) *RootComponent {
	more := Root("").Variant(Subtle).Palette(ui.PaletteGray)
	more.element.RemoveAttribute("aria-hidden")
	more.element.Role("img")
	more.element.Aria("label", strconv.Itoa(count)+" more")
	fallback := more.fallback.GetNode()
	for fallback.FirstChild != nil {
		fallback.RemoveChild(fallback.FirstChild)
	}
	more.fallback.Children(element.Text("+" + strconv.Itoa(count)))
	return more
}
