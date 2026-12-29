package clientonly

// RootComponent is content shown once Alpine starts.
type RootComponent struct {
	children []IsComponent
	fallback []IsComponent
}

// Root shows children once Alpine starts.
func Root(children ...IsComponent) *RootComponent {
	return &RootComponent{children: children}
}

// Fallback shows children until Alpine starts, and for good without
// JavaScript.
func (clientOnly *RootComponent) Fallback(children ...IsComponent) *RootComponent {
	clientOnly.fallback = children
	return clientOnly
}

// Element returns the block: the cloaked content, then the fallback.
func (clientOnly *RootComponent) Element() *HtmlElement {
	content := Div().Element()
	recipe.Part(content, partContent)
	Alpine(content).Cloak()
	for _, child := range clientOnly.children {
		content.Children(child.Element())
	}

	fallback := Div().Element()
	recipe.Part(fallback, partFallback)
	for _, child := range clientOnly.fallback {
		fallback.Children(child.Element())
	}

	root := Div(content, fallback).Element()
	recipe.Part(root, RootPart)
	Alpine(root).Data(map[string]any{})
	return root
}

// Component returns the block for utility styles.
func (clientOnly *RootComponent) Component() *Comp { return &Comp{El: clientOnly.Element()} }
