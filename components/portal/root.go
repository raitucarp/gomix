package portal

// RootComponent is content moved elsewhere in the page.
type RootComponent struct {
	children  []IsComponent
	container Container
	disabled  bool
}

// Root moves children to the end of the page body.
func Root(children ...IsComponent) *RootComponent {
	return &RootComponent{children: children, container: DefaultContainer}
}

// Container moves the content into the element selector matches instead.
func (portal *RootComponent) Container(selector Container) *RootComponent {
	portal.container = selector
	return portal
}

// Disabled leaves the content where it is written.
func (portal *RootComponent) Disabled() *RootComponent {
	portal.disabled = true
	return portal
}

// Element returns the portal: a root that gives the content an Alpine
// scope, and a template that x-teleport moves.
func (portal *RootComponent) Element() *HtmlElement {
	content := Div().Element()
	recipe.Part(content, partContent)
	for _, child := range portal.children {
		content.Children(child.Element())
	}

	root := Div().Element()
	recipe.Part(root, RootPart)
	if portal.disabled {
		return root.Children(content)
	}
	Alpine(root).Data(map[string]any{})
	template := Template(content).Element()
	Alpine(template).Teleport(string(portal.container))
	return root.Children(template)
}

// Component returns the portal for utility styles.
func (portal *RootComponent) Component() *Comp { return &Comp{El: portal.Element()} }
