package password_input

import "strconv"

// RootComponent is a password input: the field, its visibility toggle and
// its optional strength meter.
type RootComponent struct {
	element  *HtmlElement
	input    *HtmlElement
	toggle   *HtmlElement
	strength *HtmlElement
	options  options
}

// Root renders a password input. Name it, as any field, with Name.
func Root() *RootComponent {
	password := &RootComponent{element: Div().Element()}
	recipe.Part(password.element, RootPart)

	password.input = Input().Type(PasswordInputType).Element()
	recipe.Part(password.input, partInput)
	password.input.AddAttribute("autocomplete", string(CurrentPassword))
	password.input.AddAttribute("spellcheck", "false")
	inputBinding.Bind(password.input)

	password.toggle = toggle()
	control := Div(password.input, password.toggle).Element()
	recipe.Part(control, partControl)

	password.element.Children(control)
	password.attach()
	return password
}

// toggle renders the button that shows or hides the password: an eye when
// the password is hidden and a crossed-out eye when it shows.
func toggle() *HtmlElement {
	showGlyph := GlyphRender(GlyphEye)
	showGlyphBinding.Bind(showGlyph)
	hideGlyph := GlyphRender(GlyphEyeOff)
	hideGlyphBinding.Bind(hideGlyph)
	recipe.Part(showGlyph, partIndicator)
	recipe.Part(hideGlyph, partIndicator)

	button := Button(showGlyph, hideGlyph).Type(ButtonTypeButton).Element()
	recipe.Part(button, partToggle)
	button.AriaTranslation("label", Messages.ShowPassword())
	button.Aria("pressed", "false")
	button.AddAttributeBool("hidden") // shown once the script runs
	toggleBinding.Bind(button)
	return button
}

// attach (re)creates the behaviour with the current options.
func (password *RootComponent) attach() {
	passwordInputData.Attach(password.element, password.options)
}

// Name names the field in the submitted form.
func (password *RootComponent) Name(name string) *RootComponent {
	password.input.AddAttribute("name", name)
	return password
}

// Id sets the field's id, so a label can point at it.
func (password *RootComponent) Id(id string) *RootComponent {
	password.input.AddAttribute("id", id)
	return password
}

// Placeholder sets the hint shown while the field is empty.
func (password *RootComponent) Placeholder(text string) *RootComponent {
	password.input.AddAttribute("placeholder", text)
	return password
}

// AutoComplete says which password the field asks for: CurrentPassword
// (the default) or NewPassword.
func (password *RootComponent) AutoComplete(kind AutoComplete) *RootComponent {
	password.input.AddAttribute("autocomplete", string(kind))
	return password
}

// MinimumLength rejects passwords shorter than length characters.
func (password *RootComponent) MinimumLength(length int) *RootComponent {
	password.input.AddAttribute("minlength", strconv.Itoa(length))
	return password
}

// ToggleLabel names the visibility button for assistive technology, in
// place of "Show password". The button is a toggle: its pressed state says
// whether the password shows.
func (password *RootComponent) ToggleLabel(label string) *RootComponent {
	password.toggle.Aria("label", label)
	return password
}

// DefaultVisible shows the password when the page loads.
func (password *RootComponent) DefaultVisible() *RootComponent {
	password.options.Visible = true
	password.input.AddAttribute("type", "text")
	password.toggle.Aria("pressed", "true")
	password.attach()
	return password
}

// Strength adds a meter under the field that rates the password as it is
// typed, from "Too weak" to "Strong". Pass five labels to word the ratings
// yourself, weakest first.
func (password *RootComponent) Strength(labels ...string) *RootComponent {
	password.options.Labels = nil
	if len(labels) == len(strengthMessages) {
		password.options.Labels = labels
	}
	for _, said := range strengthMessages {
		said.message.Attach(password.element, said.template)
	}
	password.attach()
	if password.strength == nil {
		password.strength = strength()
		password.element.Children(password.strength)
	}
	return password
}

// strength renders the meter and its rating text. The meter's low, high and
// optimum let the browser colour it red, yellow or green.
func strength() *HtmlElement {
	meter := Meter(Text("")).Min(0).Max(4).Low(2).High(3).Optimum(4).Value(0).Element()
	recipe.Part(meter, partMeter)
	meter.AriaTranslation("label", Messages.PasswordStrength())
	meterBinding.Bind(meter)

	text := Span().Element()
	recipe.Part(text, partStrengthText)
	text.Aria("live", "polite")
	strengthTextBinding.Bind(text)

	group := Div(meter, text).Element()
	recipe.Part(group, partStrength)
	group.AddAttributeBool("hidden") // shown once the script runs
	strengthBinding.Bind(group)
	return group
}

// Required makes the field required.
func (password *RootComponent) Required() *RootComponent {
	password.input.AddAttributeBool("required")
	return password
}

// Disabled disables the field and its toggle.
func (password *RootComponent) Disabled() *RootComponent {
	password.input.AddAttributeBool("disabled")
	password.toggle.AddAttributeBool("disabled")
	password.element.AddAttributeBool("data-disabled")
	return password
}

// ReadOnly lets the field be read and copied but not changed.
func (password *RootComponent) ReadOnly() *RootComponent {
	password.input.AddAttributeBool("readonly")
	return password
}

// Invalid marks the field as failing validation.
func (password *RootComponent) Invalid() *RootComponent {
	password.input.Aria("invalid", "true")
	password.element.AddAttributeBool("data-invalid")
	return password
}

// Variant sets the field's look.
func (password *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(password.element, KeyVariant, string(variant))
	return password
}

// Size sets the field's size.
func (password *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(password.element, KeySize, string(size))
	return password
}

// Palette sets the colour of the field's focus ring.
func (password *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(password.element, palette)
	return password
}

// Element returns the password input's element.
func (password *RootComponent) Element() *HtmlElement { return password.element }

// Component returns the password input for utility styles.
func (password *RootComponent) Component() *Comp { return &Comp{El: password.element} }
