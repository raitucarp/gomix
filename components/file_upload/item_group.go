package file_upload

// ItemGroupComponent lists the chosen files.
type ItemGroupComponent struct {
	element *HtmlElement
}

// ItemGroup renders the list of chosen files, which the behaviour script
// fills from its item template: each file's preview, name and size, and a
// button that removes it.
func ItemGroup() *ItemGroupComponent {
	element := Ul().Element()
	recipe.Part(element, partItemGroup)
	element.AddAttributeBool("hidden") // shown once files are chosen
	itemGroupBinding.Bind(element)
	element.Children(itemTemplate())
	return &ItemGroupComponent{element: element}
}

// itemTemplate renders the template the script copies for each file.
func itemTemplate() *HtmlElement {
	image := Img().Alt("").Element() // Img ignores its argument
	recipe.Part(image, partItemPreviewImage)
	image.AddAttributeBool("hidden")
	icon := Span(GlyphRender(Document)).Element()
	recipe.Part(icon, partItemPreviewIcon)
	preview := Span(icon).Element()
	preview.Children(image)
	recipe.Part(preview, partItemPreview)

	name := Span().Element()
	recipe.Part(name, partItemName)
	size := Span().Element()
	recipe.Part(size, partItemSizeText)
	text := Span(name).Element()
	text.Children(size)
	recipe.Part(text, partItemText)

	remove := Button().Type(ButtonTypeButton).Element()
	remove.Children(GlyphRender(GlyphClose))
	recipe.Part(remove, partItemDeleteTrigger)
	remove.AriaTranslation("label", Messages.Remove())
	itemDeleteTriggerBinding.Bind(remove)

	item := Li(preview).Element()
	item.Children(text, remove)
	recipe.Part(item, partItem)

	template := Template(item).Element()
	recipe.Part(template, partItemTemplate)
	return template
}

// Element returns the item group's element.
func (group *ItemGroupComponent) Element() *HtmlElement { return group.element }
