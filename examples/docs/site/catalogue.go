package site

// CatalogueCategory groups components on the catalogue page.
type CatalogueCategory struct {
	Title      string
	Components []string
}

// Catalogue is every gomix component: the Open UI component concepts and the
// components common across UI libraries, one component per concept, by
// category.
// Component pages are ordered by it, and the catalogue page lists it.
var Catalogue = []CatalogueCategory{
	{"Layout", []string{"Box", "Flex", "Stack", "Grid", "SimpleGrid", "Container", "Center", "Separator", "AspectRatio", "Bleed", "Indicator", "Group", "Wrap", "ScrollArea", "Splitter", "Toolbar"}},
	{"Typography", []string{"Text", "Heading", "Link", "StretchedLink", "Code", "CodeBlock", "Kbd", "List", "Blockquote", "Em", "Highlight", "Mark", "Prose"}},
	{"Buttons", []string{"Button", "IconButton", "CloseButton", "Toggle", "DownloadButton"}},
	{"Forms", []string{"Form", "Field", "Fieldset", "Input", "Textarea", "Checkbox", "CheckboxCard", "Radio", "RadioCard", "Switch", "NativeSelect", "NativeCheckbox", "NativeRadio", "NumberInput", "PinInput", "PasswordInput", "Slider", "Rating", "SegmentedControl", "InlineEdit", "TagsInput", "FileUpload", "ColorPicker", "ColorSwatch"}},
	{"Collections", []string{"Select", "Combobox", "Listbox", "Command", "TreeView"}},
	{"Overlays", []string{"Dialog", "Drawer", "Popover", "Tooltip", "ToggleTip", "HoverCard", "Menu", "ActionBar", "FloatingPanel"}},
	{"Disclosure", []string{"Accordion", "Collapsible", "Tabs", "Breadcrumb", "Pagination", "Steps", "Carousel", "NavigationMenu", "Tour"}},
	{"Feedback", []string{"Alert", "Spinner", "Progress", "ProgressCircle", "Meter", "Skeleton", "Status", "EmptyState", "Toast"}},
	{"Data display", []string{"Badge", "Tag", "Avatar", "Card", "Chat", "Icon", "Image", "Clipboard", "DataList", "Marquee", "QRCode", "Statistic", "Table", "Timeline"}},
	{"Date and time", []string{"DateInput", "DatePicker", "Calendar"}},
	{"Formatting", []string{"FormatNumber", "FormatByte", "FormatDate"}},
	{"Utilities", []string{"CheckboxIndicator", "RadioIndicator", "Show", "Portal", "Presence", "ClientOnly", "SkipNav", "VisuallyHidden", "ThemeScope"}},
}

// catalogueSize is how many components Catalogue lists.
func catalogueSize() int {
	size := 0
	for _, category := range Catalogue {
		size += len(category.Components)
	}
	return size
}

// cataloguePosition orders component pages by their place in Catalogue.
func cataloguePosition(name string) int {
	position := 0
	for _, category := range Catalogue {
		for _, component := range category.Components {
			position++
			if component == name {
				return position
			}
		}
	}
	return position + 1
}

// catalogueCategory returns the title of the category a component is in,
// or "" when the catalogue does not list it.
func catalogueCategory(name string) string {
	for _, category := range Catalogue {
		for _, component := range category.Components {
			if component == name {
				return category.Title
			}
		}
	}
	return ""
}
