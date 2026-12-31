package chat

// ComposerComponent is the form in which the reader writes a message.
type ComposerComponent struct {
	element *HtmlElement
	field   *TextareaRootComponent
	send    *ButtonRootComponent
}

// Composer renders a form with a text field that grows with its text and
// a send button. Enter sends the message and Shift+Enter starts a new
// line; once htmx has sent it, the field is emptied for the next one.
// ComposerActions among children go before the field, such as a button to
// attach a file; other children go between the field and the send button.
// The text is submitted as "message" unless Name says otherwise.
func Composer(children ...IsComponent) *ComposerComponent {
	element := Form().Element()
	composerRecipe.Part(element, RootPart)

	field := Textarea().Name(defaultFieldName).Rows(1).Autoresize().Required()
	field.Element().AriaTranslation("label", Messages.Message())
	field.Element().AddAttributeBool(submitOnEnterAttribute)
	holder := Div().Element()
	composerRecipe.Part(holder, partInput)
	holder.Children(field.Element())

	send := Button(GlyphRender(GlyphSend)).Type(ButtonTypeSubmit)
	send.Element().AddAttributeBool("data-icon-only")
	send.Element().AriaTranslation("label", Messages.SendMessage())

	var before, after []IsComponent
	for _, child := range children {
		if actions, isActions := child.(*ComposerActionsComponent); isActions {
			before = append(before, actions)
			continue
		}
		after = append(after, child)
	}
	for _, child := range before {
		element.Children(child.Element())
	}
	element.Children(holder)
	for _, child := range after {
		element.Children(child.Element())
	}
	element.Children(send.Element())

	composer := &ComposerComponent{element: element, field: field, send: send}
	return composer.Size(SizeMd)
}

// Name sets the name the text is submitted under.
func (composer *ComposerComponent) Name(name string) *ComposerComponent {
	composer.field.Name(name)
	return composer
}

// Placeholder sets the hint shown while the field is empty, such as
// "Write a message".
func (composer *ComposerComponent) Placeholder(text string) *ComposerComponent {
	composer.field.Placeholder(text)
	return composer
}

// Label renames the field for assistive technology, in place of
// "Message".
func (composer *ComposerComponent) Label(label string) *ComposerComponent {
	composer.field.Element().Aria("label", label)
	return composer
}

// MaxLength sets the longest message, in characters.
func (composer *ComposerComponent) MaxLength(characters int) *ComposerComponent {
	composer.field.MaxLength(characters)
	return composer
}

// Action posts the form to address when htmx does not send it.
func (composer *ComposerComponent) Action(address string) *ComposerComponent {
	composer.element.AddAttribute("action", address)
	composer.element.AddAttribute("method", "post")
	return composer
}

// Id sets the form's id.
func (composer *ComposerComponent) Id(identifier string) *ComposerComponent {
	composer.element.AddAttribute("id", identifier)
	return composer
}

// Disabled disables the field and the send button, as while the
// conversation is closed.
func (composer *ComposerComponent) Disabled() *ComposerComponent {
	composer.field.Disabled()
	composer.send.Disabled()
	return composer
}

// Size sets the size of the field and the send button.
func (composer *ComposerComponent) Size(size Size) *ComposerComponent {
	composer.field.Size(TextareaSize(size))
	composer.send.Size(ButtonSize(size))
	composerRecipe.Set(composer.element, KeySize, string(size))
	return composer
}

// Palette sets the colour of the send button and of the field's focus
// ring.
func (composer *ComposerComponent) Palette(palette Palette) *ComposerComponent {
	SetPalette(composer.element, palette)
	return composer
}

// Element returns the form's element.
func (composer *ComposerComponent) Element() *HtmlElement { return composer.element }

// Component returns the form for utility styles.
func (composer *ComposerComponent) Component() *Comp { return &Comp{El: composer.element} }

// ComposerActionsComponent holds buttons before a composer's field.
type ComposerActionsComponent struct {
	element *HtmlElement
}

// ComposerActions renders buttons, such as one to attach a file, before
// a composer's field.
func ComposerActions(children ...IsComponent) *ComposerActionsComponent {
	element := Div().Element()
	composerRecipe.Part(element, partActions)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ComposerActionsComponent{element: element}
}

// Element returns the actions' element.
func (actions *ComposerActionsComponent) Element() *HtmlElement { return actions.element }

// defaultFieldName is the name a composer's text is submitted under.
const defaultFieldName = "message"

// submitOnEnterAttribute marks a field that Enter submits.
const submitOnEnterAttribute = "data-submit-on-enter"
