package fieldset

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/internal/generatedname"
	"hash/fnv"
	"strconv"
	"strings"
)

// RootComponent is a fieldset: a captioned group of controls.
type RootComponent struct {
	element    *element.HtmlElement
	helpers    []*HelperTextComponent
	errors     []*ErrorTextComponent
	identifier string
	invalid    bool
}

// Root renders a fieldset around its children: a Legend, then helper and
// error texts and the Content, in the order given.
func Root(children ...components.IsComponent) *RootComponent {
	fieldset := &RootComponent{element: element.FieldSet().Element()}
	recipe.Part(fieldset.element, ui.RootPart)
	for _, child := range children {
		fieldset.element.Children(child.Element())
		switch part := child.(type) {
		case *HelperTextComponent:
			fieldset.helpers = append(fieldset.helpers, part)
		case *ErrorTextComponent:
			fieldset.errors = append(fieldset.errors, part)
		}
	}
	// The generated names in the content end the id, for the page to
	// number, so the id reads the same whatever order pages render in.
	hashed, names := generatedname.Hashable(fieldset.element.Render())
	hash := fnv.New32a()
	hash.Write([]byte(hashed))
	fieldset.identifier = "gomix-fieldset-" + strconv.FormatUint(uint64(hash.Sum32()), 36) + names
	fieldset.wire()
	return fieldset
}

// wire gives the texts ids and links them to the fieldset.
func (fieldset *RootComponent) wire() {
	var described []string
	for index, helper := range fieldset.helpers {
		identifier := partIdentifier(fieldset.identifier, "helper", index)
		helper.element.AddAttribute("id", identifier)
		described = append(described, identifier)
	}
	for index, errorText := range fieldset.errors {
		identifier := partIdentifier(fieldset.identifier, "error", index)
		errorText.element.AddAttribute("id", identifier)
		if fieldset.invalid {
			errorText.element.RemoveAttribute("hidden")
			described = append(described, identifier)
		}
	}
	if len(described) > 0 {
		fieldset.element.AriaDescribedBy(element.ElementIdentifier(strings.Join(described, " ")))
	}
}

// partIdentifier is the id of the index-th text of a kind.
func partIdentifier(fieldset string, kind string, index int) string {
	identifier := fieldset + "-" + kind
	if index > 0 {
		identifier += "-" + strconv.Itoa(index+1)
	}
	return identifier
}

// Id sets the fieldset's id; its texts get ids derived from it. Without
// it the ids are derived from the fieldset's content.
func (fieldset *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	fieldset.identifier = string(identifier)
	fieldset.element.AddAttribute("id", string(identifier))
	fieldset.wire()
	return fieldset
}

// Name names the group in the submitted form's elements collection.
func (fieldset *RootComponent) Name(name string) *RootComponent {
	fieldset.element.AddAttribute("name", name)
	return fieldset
}

// Disabled disables every control inside the fieldset, except those in
// its legend.
func (fieldset *RootComponent) Disabled() *RootComponent {
	fieldset.element.AddAttributeBool("disabled")
	fieldset.element.AddAttributeBool("data-disabled")
	return fieldset
}

// Invalid marks the group as invalid and shows its error text.
func (fieldset *RootComponent) Invalid() *RootComponent {
	fieldset.invalid = true
	fieldset.element.AddAttributeBool("data-invalid")
	fieldset.wire()
	return fieldset
}

// Size sets the size of the legend, texts and spacing.
func (fieldset *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(fieldset.element, ui.KeySize, string(size))
	return fieldset
}

// Element returns the fieldset's element.
func (fieldset *RootComponent) Element() *element.HtmlElement { return fieldset.element }

// Component returns the fieldset for utility styles.
func (fieldset *RootComponent) Component() *components.Comp {
	return &components.Comp{El: fieldset.element}
}
