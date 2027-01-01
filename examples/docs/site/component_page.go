package site

import "strings"

// ComponentPage is everything a component's page shows.
type ComponentPage struct {
	Name    string
	Summary string
	// AlsoKnownAs lists the names other libraries use for the component.
	AlsoKnownAs []string
	Examples    []Demonstration
	Parts       []AnatomyPart
	Keyboard    []KeyBinding
	// Accessibility notes the roles and attributes the component renders.
	Accessibility []string
	// Playground, set up with Play, replaces the playground made from
	// the first example.
	Playground PlaygroundSetup
}

// Demonstration is one live example of a component.
type Demonstration struct {
	Title  string
	Render func() IsComponent
}

// Demonstrate shows what render returns, under a title, with its code.
func Demonstrate(title string, render func() IsComponent) Demonstration {
	return Demonstration{Title: title, Render: render}
}

// AnatomyPart is one part of a component's anatomy.
type AnatomyPart struct {
	Name    string
	Element string
	Purpose string
}

// Anatomy describes a part: its name, the HTML element it renders and what
// it is for.
func Anatomy(name string, element string, purpose string) AnatomyPart {
	return AnatomyPart{Name: name, Element: element, Purpose: purpose}
}

// KeyBinding is what a key does.
type KeyBinding struct {
	Keys   string
	Action string
}

// Keystroke says what pressing keys does.
func Keystroke(keys string, action string) KeyBinding {
	return KeyBinding{Keys: keys, Action: action}
}

func (component ComponentPage) documentationPage() DocumentationPage {
	return DocumentationPage{
		Section: Components,
		Order:   cataloguePosition(component.Name),
		Slug:    slug(component.Name),
		Title:   component.Name,
		Summary: component.Summary,
		Group:   catalogueGroup(component.Name),
		Icon:    componentIcons[component.Name],
		Content: component.render,
	}
}

func (component ComponentPage) render() IsComponent {
	blocks := []IsElement{Headline(component.Name), Lead(component.Summary)}
	if len(component.AlsoKnownAs) > 0 {
		blocks = append(blocks, Paragraph(SiteMessages.AlsoKnownAs(strings.Join(component.AlsoKnownAs, ", "))))
	}
	if play, found := playgroundFor(component); found {
		blocks = append(blocks,
			Subheading(SiteMessages.Playground()),
			Paragraph(play.introduction(component.Name)),
			play.view(),
		)
	}
	if len(component.Examples) > 0 {
		blocks = append(blocks, Subheading(SiteMessages.Examples()))
		for _, demo := range component.Examples {
			blocks = append(blocks, Example(demo.Title, demo.Render))
		}
	}
	if len(component.Parts) > 0 {
		var rows [][]string
		for _, part := range component.Parts {
			rows = append(rows, []string{part.Name, part.Element, part.Purpose})
		}
		blocks = append(blocks, Subheading(SiteMessages.Anatomy()), DataTable([]LanguagePhrase{SiteMessages.Part(), SiteMessages.Element(), SiteMessages.Purpose()}, rows...))
	}
	if len(component.Keyboard) > 0 {
		var rows [][]string
		for _, binding := range component.Keyboard {
			rows = append(rows, []string{binding.Keys, binding.Action})
		}
		blocks = append(blocks, Subheading(SiteMessages.Keyboard()), DataTable([]LanguagePhrase{SiteMessages.Keys(), SiteMessages.Action()}, rows...))
	}
	if len(component.Accessibility) > 0 {
		blocks = append(blocks, Subheading(SiteMessages.Accessibility()), Bullets(component.Accessibility...))
	}
	return Content(blocks...)
}

// slug turns a component name into its page's path: "IconButton" becomes
// "icon-button".
func slug(name string) string {
	var path strings.Builder
	for index, letter := range name {
		if index > 0 && letter >= 'A' && letter <= 'Z' {
			path.WriteByte('-')
		}
		path.WriteRune(letter)
	}
	return strings.ToLower(path.String())
}
