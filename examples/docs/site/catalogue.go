package site

// CatalogueCategory groups components on the catalogue page.
type CatalogueCategory struct {
	Group      *PageGroup
	Components []string
}

// Catalogue is every gomix component: the Open UI component concepts and the
// components common across UI libraries, one component per concept, by
// category.
// Component pages are ordered by it, and the catalogue page lists it.
var Catalogue = []CatalogueCategory{
	{LayoutGroup, []string{"Box", "Flex", "Stack", "Grid", "SimpleGrid", "Container", "Center", "Separator", "AspectRatio", "Bleed", "Indicator", "Group", "Wrap", "ScrollArea", "Splitter", "Toolbar"}},
	{TypographyGroup, []string{"Text", "Heading", "Link", "StretchedLink", "Code", "CodeBlock", "Kbd", "List", "Blockquote", "Em", "Highlight", "Mark", "Prose"}},
	{ButtonsGroup, []string{"Button", "IconButton", "CloseButton", "Toggle", "DownloadButton"}},
	{FormsGroup, []string{"Form", "StructForm", "Wizard", "Field", "Fieldset", "Input", "Textarea", "Checkbox", "CheckboxCard", "Radio", "RadioCard", "Switch", "NativeSelect", "NativeCheckbox", "NativeRadio", "NumberInput", "PinInput", "PasswordInput", "Slider", "Rating", "SegmentedControl", "InlineEdit", "TagsInput", "FileUpload", "ColorPicker", "ColorSwatch"}},
	{CollectionsGroup, []string{"Select", "Combobox", "Listbox", "Command", "TreeView", "Kanban"}},
	{OverlaysGroup, []string{"Dialog", "Drawer", "Popover", "Tooltip", "ToggleTip", "HoverCard", "Menu", "ActionBar", "FloatingPanel"}},
	{DisclosureGroup, []string{"Accordion", "Collapsible", "Tabs", "Breadcrumb", "Pagination", "LoadMore", "Steps", "Carousel", "NavigationMenu", "Tour"}},
	{FeedbackGroup, []string{"Alert", "Spinner", "Progress", "ProgressCircle", "Meter", "Skeleton", "Status", "EmptyState", "Toast", "NotificationCenter"}},
	{DataDisplayGroup, []string{"Badge", "Tag", "Avatar", "Card", "Chat", "Icon", "Image", "Clipboard", "DataList", "Marquee", "QRCode", "Statistic", "Table", "DataGrid", "VirtualList", "Timeline", "ApiReference"}},
	{DateAndTimeGroup, []string{"DateInput", "DatePicker", "Calendar", "Scheduler"}},
	{FormattingGroup, []string{"FormatNumber", "FormatByte", "FormatDate"}},
	{MarketingGroup, []string{"Hero", "Pricing", "Testimonial", "CallToAction"}},
	{UtilitiesGroup, []string{"CheckboxIndicator", "RadioIndicator", "Show", "Portal", "Presence", "ClientOnly", "SkipNav", "VisuallyHidden", "ThemeScope", "PrintDocument"}},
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

// catalogueGroup returns the group of the category a component is in,
// or nil when the catalogue does not list it.
func catalogueGroup(name string) *PageGroup {
	for _, category := range Catalogue {
		for _, component := range category.Components {
			if component == name {
				return category.Group
			}
		}
	}
	return nil
}
