package file_upload

import (
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// ItemGroupComponent lists the chosen files.
type ItemGroupComponent struct {
	element *element.HtmlElement
}

// ItemGroup renders the list of chosen files, which the behaviour script
// fills from its item template: each file's preview, name and size, and a
// button that removes it.
func ItemGroup() *ItemGroupComponent {
	element := element.Ul().Element()
	recipe.Part(element, partItemGroup)
	element.AddAttributeBool("hidden") // shown once files are chosen
	itemGroupBinding.Bind(element)
	element.Children(itemTemplate())
	return &ItemGroupComponent{element: element}
}

// itemTemplate renders the template the script copies for each file.
func itemTemplate() *element.HtmlElement {
	image := element.Img().Alt("").Element() // Img ignores its argument
	recipe.Part(image, partItemPreviewImage)
	image.AddAttributeBool("hidden")
	icon := element.Span(glyph.Render(glyph.Document)).Element()
	recipe.Part(icon, partItemPreviewIcon)
	preview := element.Span(icon).Element()
	preview.Children(image)
	recipe.Part(preview, partItemPreview)

	name := element.Span().Element()
	recipe.Part(name, partItemName)
	size := element.Span().Element()
	recipe.Part(size, partItemSizeText)
	text := element.Span(name).Element()
	text.Children(size)
	recipe.Part(text, partItemText)

	remove := element.Button().Type(element.ButtonTypeButton).Element()
	remove.Children(glyph.Render(ui.GlyphClose))
	recipe.Part(remove, partItemDeleteTrigger)
	remove.AriaTranslation("label", messages.Messages.Remove())
	itemDeleteTriggerBinding.Bind(remove)

	item := element.Li(preview).Element()
	item.Children(text, remove)
	recipe.Part(item, partItem)

	template := element.Template(item).Element()
	recipe.Part(template, partItemTemplate)
	return template
}

// Element returns the item group's element.
func (group *ItemGroupComponent) Element() *element.HtmlElement { return group.element }
